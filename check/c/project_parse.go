package c

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/check/lowered"
)

const unitStart = "#include <support/shared.h>\n"

// Check the wrapper literally. The remaining grammar accepts no macros,
// search paths, line splicing or additional includes.
func unguard(name, text string) (string, bool) {
	sum := sha256.Sum256([]byte(name))
	guard := fmt.Sprintf("VR_HEADER_%X", sum[:8])
	body, a := strings.CutPrefix(text, "#ifndef "+guard+"\n#define "+guard+"\n")
	body, b := strings.CutSuffix(body, "\n#endif\n")
	return body, a && b
}

func (x *placementIndex) parse(low *lowered.Program) (*program, error) {
	heading := head
	base, ok := unguard(headPath, x.files[headPath])
	if !ok || x.invalid || base != heading {
		return nil, errors.New(tagBadProject, "wrong checked helpers or duplicate definition")
	}
	typesText, ok := unguard(typesPath, x.files[typesPath])
	body, inc := strings.CutPrefix(typesText, "#include <support/base.h>\n")
	if !ok || !inc {
		return nil, errors.New(tagBadProject, "invalid type header")
	}
	tokens, err := lex(body, 1)
	if err != nil {
		return nil, err
	}
	f, err := parse(tokens, low.Sanitizer, low.Word)
	if err != nil {
		return nil, err
	}
	if len(f.bodies)+len(f.prototypes)+len(f.variables)+len(f.parts) > 0 {
		return nil, errors.New(tagBadProject, "unexpected definition in type header")
	}
	decls := map[string]*prototype{}
	vars := map[string]*variable{}
	expected := map[string]*variable{}
	paths := []string{sharedPath}
	for _, name := range slices.Sorted(maps.Keys(x.files)) {
		if strings.HasSuffix(name, ".c") && !x.outside[name] && name != threadPath {
			paths = append(paths, name)
		}
	}
	for _, path := range paths {
		isHeader := path == sharedPath
		source := x.files[path]
		start := unitStart
		if isHeader {
			var guarded bool
			source, guarded = unguard(path, source)
			if !guarded {
				return nil, errors.New(tagBadProject, "invalid shared header guard")
			}
			start = "#include <support/types.h>\n"
		}
		if path == entryPath && low.Word == 4 {
			start += moduleHead
		}
		source, prefix := strings.CutPrefix(source, start)
		if !prefix || strings.Contains(source, "\\\n") {
			return nil, errors.New(tagBadProject, "invalid include sequence", "file", path)
		}
		unit, err := parseUnit(f, low, source)
		if err != nil {
			return nil, err
		}
		for _, d := range unit.prototypes {
			inline := isHeader && d.hosted != nil && d.hosted.body != nil
			if decls[d.name] != nil || d.static == isHeader && !inline || x.shared[d.name] != isHeader || !isHeader && x.owner[d.name] != path {
				return nil, errors.New(tagBadProject, "wrong prototype linkage, owner or count", "file", path, "symbol", d.name)
			}
			decls[d.name] = d
		}
		for _, v := range unit.variables {
			if isHeader {
				if !v.extern || v.value != nil || v.static || len(v.more) > 0 || expected[v.name] != nil || !x.shared[v.name] {
					return nil, errors.New(tagBadProject, "wrong shared object declaration", "symbol", v.name)
				}
				expected[v.name] = v
				if x.owner[v.name] == "" {
					vars[v.name] = v
				}
				continue
			}
			if v.extern || x.owner[v.name] != path || v.static == x.shared[v.name] || vars[v.name] != nil {
				return nil, errors.New(tagBadProject, "wrong object owner, linkage or count", "file", path, "symbol", v.name)
			}
			if v.value == nil {
				if expected[v.name] != nil || len(v.more) > 0 {
					return nil, errors.New(tagBadProject, "extra forward declaration", "symbol", v.name)
				}
				expected[v.name] = v
				continue
			}
			before := expected[v.name]
			if before == nil && !v.static || before != nil && (before.constant != v.constant || !sameType(before.typ, v.typ)) {
				return nil, errors.New(tagBadProject, "inconsistent object declaration", "symbol", v.name)
			}
			vars[v.name] = v
		}
		for _, fn := range unit.bodies {
			if x.owner[fn.name] != path || decls[fn.name] == nil || fn.static == x.shared[fn.name] {
				return nil, errors.New(tagBadProject, "wrong function owner or linkage", "file", path, "symbol", fn.name)
			}
			f.bodies = append(f.bodies, fn)
		}
		if len(unit.parts) != 0 && path != entryPath {
			return nil, errors.New(tagBadProject, "runtime entry outside its unit", "file", path)
		}
		f.parts = append(f.parts, unit.parts...)
	}
	if !x.resolve(f, decls, vars) {
		return nil, errors.New(tagBadProject, "missing or unexpected C declaration")
	}
	if low.Thread != nil && !validThreads(low, x.files[threadPath]) {
		return nil, errors.New(tagBadProject, "incorrect thread adapter")
	}
	p := newProgram(low, f)
	p.shared = x.shared
	return p, nil
}

func parseUnit(types *file, low *lowered.Program, source string) (*file, error) {
	tokens, err := lex(source, 2)
	if err != nil {
		return nil, err
	}
	unit := &file{types: types.types, functions: types.functions, structs: types.structs}
	p := &parser{list: tokens, types: unit.types, f: unit, word: low.Word, sanitizer: low.Sanitizer, phase: prototypePhase}
	for p.at().kind != endToken {
		if p.peek(0) == "typedef" || p.peek(0) == "struct" {
			return nil, errors.New(tagBadProject, "type outside common type header")
		}
		p.declaration()
	}
	if p.err != nil {
		return nil, p.err
	}
	return unit, nil
}

// The thread adapter is a fixed translation unit. Its documented
// variants omit declarations and bodies not requested by the program.
func validThreads(p *lowered.Program, have string) bool {
	wanted := map[string]bool{}
	for _, fn := range p.Functions {
		wanted[fn.Extern] = true
	}
	var sections []string
	for _, block := range strings.Split(strings.TrimSpace(threadTemplate), "\n\n") {
		var lines []string
		for _, line := range strings.Split(block, "\n") {
			omit := false
			for _, sym := range []string{threadName, "vr_sizeof_mutex", "vr_sizeof_cond", "vr_thread_entry", "vr_thread_main"} {
				if strings.Contains(line, sym+"(") {
					if sym == "vr_thread_entry" || sym == "vr_thread_main" {
						sym = threadName
					}
					omit = !wanted[sym]
					break
				}
			}
			if omit {
				if strings.HasSuffix(line, "{") {
					lines = nil
					break
				}
				continue
			}
			lines = append(lines, line)
		}
		if len(lines) > 0 && !strings.HasSuffix(lines[len(lines)-1], "*/") {
			sections = append(sections, strings.Join(lines, "\n"))
		}
	}
	want := strings.Join(sections, "\n\n") + "\n"
	if strings.HasPrefix(p.Target, "darwin/") || strings.HasPrefix(p.Target, "ios") {
		size := "33554432"
		if p.Sanitizer == lowered.SanitizeAddress {
			size = "67108864"
		}
		want = strings.Replace(want, "(size_t)8388608;", "(size_t)"+size+";", 1)
	}
	return have == want
}

//go:embed threads.txt
var threadTemplate string
