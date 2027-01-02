package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
)

// Include private helpers and every build variant. Keep a package review
// stamp as well as the visible operation list. Dynamic dispatch, assembly,
// method values and callbacks supplied by callers need human review.
type asyncOp struct {
	flags  uint
	calls  []string
	public bool
}

const (
	callbackEdge uint = 1 << iota
	streamEdge
	waitEdge
	hostEdge
	aliasEdge
	variantEdge
	indirectEdge
)

func asyncFlags(bits uint) string {
	var out []string
	for i, s := range []string{"callback", "stream", "wait", "host", "alias", "variant", "via"} {
		if bits&(1<<i) != 0 {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, ",")
}

func boundary(name string) uint {
	switch name {
	case "Read", "Write", "ReadAt", "WriteAt", "ReadFrom", "WriteTo", "ReadByte", "ReadRune", "Seek", "Flush", "Scan", "Encode", "Decode":
		return streamEdge
	case "Lock", "RLock", "Wait", "Join", "Sleep", "Send", "Recv", "Receive", "Select", "Accept", "Handshake", "Dial", "Connect", "Query", "Exec", "RoundTrip", "Poll":
		return waitEdge
	case "Reader", "Writer", "ReadWriter", "Handler", "RoundTripper", "Scanner", "Valuer", "Conn", "Listener", "FS", "FileSystem", "Driver":
		return callbackEdge
	}
	return 0
}

type asyncGraph map[string]*asyncOp

func (g asyncGraph) op(key string) *asyncOp {
	if g[key] == nil {
		g[key] = &asyncOp{}
	}
	return g[key]
}

func (g asyncGraph) scan(pkg string, tree *ast.File, variant bool) {
	imports := vareImports(tree)
	record := func(name string, node ast.Node, flags uint) {
		op := g.op(pkg + "." + name)
		op.public = allExported(name)
		if variant || op.calls != nil {
			flags |= variantEdge
		}
		op.flags |= flags
		if op.calls == nil {
			op.calls = []string{}
		}
		// Use a conservative union for unqualified method calls within a
		// package. Qualified references include aliases and imported helpers.
		if _, method, ok := strings.Cut(name, "."); ok {
			group := g.op(pkg + ".*." + method)
			group.calls = append(group.calls, pkg+"."+name)
		}
		ast.Inspect(node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncType:
				if d, ok := node.(*ast.FuncDecl); !ok || x != d.Type {
					op.flags |= callbackEdge
				}
			case *ast.InterfaceType:
				op.flags |= callbackEdge
			case *ast.Ident:
				op.flags |= boundary(x.Name) &^ callbackEdge
			case *ast.Field:
				if id, ok := x.Type.(*ast.Ident); ok {
					op.calls = append(op.calls, pkg+"."+id.Name)
				}
			case *ast.TypeSpec:
				if id, ok := x.Type.(*ast.Ident); ok {
					op.calls = append(op.calls, pkg+"."+id.Name)
				}
			case *ast.SelectorExpr:
				op.flags |= boundary(x.Sel.Name)
				if id, ok := x.X.(*ast.Ident); ok && imports[id.Name] != "" {
					path := imports[id.Name]
					op.calls = append(op.calls, path+"."+x.Sel.Name)
					switch path {
					case "os", "os/exec", "syscall", "syscall/js", "dynlib", "os/user":
						op.flags |= hostEdge
					}
				} else {
					op.calls = append(op.calls, pkg+".*."+x.Sel.Name)
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok {
					op.calls = append(op.calls, pkg+"."+id.Name)
				}
			}
			return true
		})
	}
	for _, decl := range tree.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) == 1 {
				name = vareReceiver(d.Recv.List[0].Type) + "." + name
			}
			flags := uint(0)
			if d.Body == nil {
				flags = hostEdge
			}
			record(name, d, flags)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					flags := uint(0)
					if s.Assign.IsValid() {
						flags = aliasEdge
					}
					record(s.Name.Name, s, flags)
					if st, ok := s.Type.(*ast.StructType); ok && st.Fields != nil {
						for _, field := range st.Fields.List {
							if _, ok := field.Type.(*ast.FuncType); ok {
								for _, id := range field.Names {
									record(s.Name.Name+"."+id.Name, field, callbackEdge)
								}
							}
						}
					}
					if it, ok := s.Type.(*ast.InterfaceType); ok && it.Methods != nil {
						for _, field := range it.Methods.List {
							for _, id := range field.Names {
								record(s.Name.Name+"."+id.Name, field, callbackEdge)
							}
						}
					}
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if exported(id.Name) {
							record(id.Name, s, 0)
						}
					}
				}
			}
		}
	}
}

func (g asyncGraph) closeEdges() {
	const waits = callbackEdge | streamEdge | waitEdge | hostEdge
	// A fixed point handles recursive wrappers and mutually recursive types.
	for changed := true; changed; {
		changed = false
		for _, op := range g {
			before := op.flags
			for _, c := range op.calls {
				if ref := g[c]; ref != nil && ref.flags&waits != 0 {
					op.flags |= ref.flags&waits | indirectEdge
				}
			}
			if before != op.flags {
				changed = true
			}
		}
	}
}

// asyncSurface reads all target files, even in a port without a PORT.md.
func asyncSurface(dir string) (map[string]string, error) {
	g := asyncGraph{}
	rows := map[string]string{}
	var names []string
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") && path != ".") {
			return fs.SkipDir
		}
		if !d.IsDir() && (strings.HasSuffix(path, ".vare") && !strings.HasSuffix(path, "_test.vare") || strings.HasSuffix(path, ".s")) {
			names = append(names, path)
		}
		return nil
	})
	if err != nil {
		return nil, errors.NewErr(tagPackageReadFailed, err).SetMetadata("dir", dir)
	}
	for _, path := range names {
		file, err := source.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
		if err != nil {
			return nil, err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		stamp := "@" + pkg
		sum := sha256.Sum256([]byte(rows[stamp] + "\x00" + path + "\x00" + string(file.Content)))
		rows[stamp] = fmt.Sprintf("%x", sum[:12])
		if strings.HasSuffix(path, ".s") {
			continue
		}
		var diags source.Diagnostics
		source.NewSet().Add(file)
		tree := parser.ParseFile(file, &diags)
		if diags.Len() != 0 || tree == nil {
			return nil, errors.New(tagPackageHasMistakes, "cannot inventory a file with syntax errors", "file", path)
		}
		g.scan(pkg, tree, bytes.Contains(file.Content, []byte("//vare:build ")) || strings.Contains(filepath.Base(path), "_"))
	}
	g.closeEdges()
	for k, op := range g {
		if op.public {
			rows[k] = asyncFlags(op.flags)
		}
	}
	return rows, nil
}

func asyncAdapters() map[string]string {
	return map[string]string{
		"direct": "", "resident": "", "review": "", "worker": "io/async.Pool.Submit", "stream": "io/async.Pool.Consume",
		"copy": "io/async.Pool.Copy", "socket": "io/async.Loop.Connect", "packet": "io/async.Loop.ListenUDP",
		"lookup": "io/async.Pool.Lookup", "tls": "crypto/tls.AsyncConn.Handshake",
		"server": "net/http.Server.Serve", "client": "net/http.Client.DoAsync", "file": "io/async.Pool.OpenFile",
		"process": "io/async.Pool.StartProcess", "event": "io/async.Loop.Channel", "service": "io/async.Pool.CurrentUser",
		"sql": "database/sql.DB.ExecAsync", "browser": "syscall/js.EventLoop.Promise",
		"loop": "io/async.Loop.Submit",
	}
}

func compareAsync(rows map[string]string, manifest string, list bool) (int, string) {
	var lines []string
	adapters := asyncAdapters()
	seen := map[string]bool{}
	if !list {
		for i, line := range strings.Split(manifest, "\n") {
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			fields := strings.Split(line, "\t")
			if len(fields) != 3 || seen[fields[0]] {
				lines = append(lines, fmt.Sprintf("invalid or duplicate inventory row %d", i+1))
				continue
			}
			name, facts, family := fields[0], fields[1], fields[2]
			seen[name] = true
			expected, present := rows[name]
			target, known := adapters[family]
			switch {
			case !present:
				lines = append(lines, name+" obsolete operation")
			case facts != expected:
				lines = append(lines, name+" review changed waits or variants: "+expected)
			case strings.HasPrefix(name, "@") != (family == "review") || !known:
				lines = append(lines, name+" missing adapter: "+family)
			case target != "" && rows[target] == "":
				lines = append(lines, name+" adapter absent: "+target)
			case (family == "direct" || family == "resident") && strings.Contains(facts, "callback"):
				lines = append(lines, name+" callback requires an adapter")
			case family == "direct" && (strings.Contains(facts, "stream") || strings.Contains(facts, "wait") || strings.Contains(facts, "host")):
				lines = append(lines, name+" possible wait requires an adapter or resident-data review")
			}
		}
	}
	for k, v := range rows {
		if list {
			class := "?"
			if strings.HasPrefix(k, "@") {
				class = "review"
			}
			lines = append(lines, k+"\t"+v+"\t"+class)
		} else if !seen[k] {
			lines = append(lines, k+" unclassified: "+v)
		}
	}
	if len(lines) == 0 {
		return exitOK, ""
	}
	slices.Sort(lines)
	code := exitFindings
	if list {
		code = exitOK
	}
	return code, strings.Join(lines, "\n") + "\n"
}

func checkAsync(dir string, list bool, out io.Writer) (int, error) {
	rows, err := asyncSurface(dir)
	if err != nil {
		return exitError, err
	}
	var src []byte
	if !list {
		src, err = os.ReadFile(filepath.Join(dir, "ASYNC.tsv"))
		if err != nil {
			return exitError, errors.NewErr(tagPortFileReadFailed, err).SetMetadata("dir", dir)
		}
	}
	code, report := compareAsync(rows, string(src), list)
	if report != "" {
		if _, err := io.WriteString(out, report); err != nil {
			return exitError, errors.NewErr(tagOutputWriteFailed, err)
		}
	}
	return code, nil
}
