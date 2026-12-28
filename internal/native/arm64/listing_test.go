package arm64_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/native/arm64"
	"github.com/rm4n0s/varemara/internal/native/walk"
	"github.com/rm4n0s/varemara/internal/rewrite"
	"github.com/rm4n0s/varemara/internal/testutil/listed"
)

// A named is a table of symbols by their names.
type named struct{ names []string }

func (n *named) Symbol(x any) int32 {
	name := walk.FeaturesFunc
	switch x := x.(type) {
	case *lower.Func:
		name = x.Symbol
	case *lower.Global:
		name = x.Symbol
	case *lower.Data:
		name = x.Symbol
	}
	if i := slices.Index(n.names, name); i >= 0 {
		return int32(i)
	}
	n.names = append(n.names, name)
	return int32(len(n.names) - 1)
}

// checkFunc is what a Panic calls.
var checkFunc = &lower.Func{Symbol: "check", Params: []*lower.Local{{Type: lower.ContextPtr}, {Type: lower.Int32Type}, {Type: lower.Int64Type}, {Type: lower.Int64Type}, {Type: lower.Int64Type}}}

// TestListing compares the code of functions with a golden file for each group of
// them: each instruction, and beside it how llvm-objdump reads it, and behind a function the
// rewrite rules that it was written with and the places where an address is filled in.
// -update asks llvm-objdump for the text. One generator writes the functions of a group, one
// after the other, so that what it keeps of one shows in the next.
// The moves listing checks that the context arrives in x0 before the two pointers.
// covers: VR-1474 VR-1477 VR-3336 VR-3337 VR-3339 VR-3341 VR-3353
func TestListing(t *testing.T) {
	without := func(funcs []*lower.Func, symbols ...string) []*lower.Func {
		return slices.DeleteFunc(funcs, func(f *lower.Func) bool { return !slices.Contains(symbols, f.Symbol) })
	}
	for _, tt := range []struct {
		name  string
		funcs []*lower.Func
	}{
		{"moves", listed.Moves()},
		{"numbers", listed.Numbers()},
		{"numbers_no_rules", without(listed.Numbers(), "numbers_int32", "numbers_uint64", "compared_int64", "truth", "pointers")},
		{"floats", listed.Floats()},
		{"places", listed.Places()},
		{"stmts", listed.Stmts()},
		{"stmts_no_check", without(listed.Stmts(), "flow")},
		{"uses", listed.Uses()},
		{"uses_no_rules", listed.Uses()},
		{"far", listed.FarPlaces()},
		{"unruled", listed.Unruled()},
		{"unruled_no_rules", listed.Unruled()},
		{"vectors", listed.Vectors(16)},
		{"vectors_wide", listed.Vectors(32)},
		{"operands_wide", []*lower.Func{listed.Operands(32)}},
		{"orders", listed.Orders(16, 32)},
		{"ready", listed.Ready(16)},
		{"ready_wide", listed.Ready(32)},
		{"widened", listed.Widened()},
		{"shuffles", listed.Shuffles(16)},
		{"shuffles_wide", listed.Shuffles(32)},
		{"more", more()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			syms, check := &named{}, checkFunc
			if strings.HasSuffix(tt.name, "_no_check") {
				check = nil
			}
			g := arm64.NewGen(syms, check)
			g.Rules.Off = strings.HasSuffix(tt.name, "_no_rules")
			codes, places, starts := map[string][]byte{}, map[string]string{}, map[string]int{}
			for i, f := range tt.funcs {
				if i == len(tt.funcs)-1 {
					// One that is too large stands between two that have code.
					large := &lower.Local{Name: "l", Type: &lower.Array{Len: 1 << 40, Elem: lower.Int8Type}}
					err := g.Func(&lower.Func{Symbol: "large", Name: "main.large", HasBody: true, Locals: []*lower.Local{large}, Body: []lower.Stmt{&lower.Return{}}})
					if appErr, ok := errors.FromError(err); !ok || !appErr.HasRoute("Gen.Func.NativeNotYet") {
						t.Fatalf("a function with a terabyte of variables gives %v", err)
					}
				}
				start, fixups := len(g.Buf.Code), len(g.Buf.Fixups)
				used := map[string]bool{}
				g.Rules.Used = func(r *rewrite.Rule) { used[r.Name] = true }
				if err := g.Func(f); err != nil {
					t.Fatalf("%s: %v", f.Symbol, err)
				}
				for _, rule := range slices.Sorted(maps.Keys(used)) {
					places[f.Symbol] += "@rule " + rule + "\n"
				}
				codes[f.Symbol], starts[f.Symbol] = slices.Clone(g.Buf.Code[start:]), start
				for _, x := range g.Buf.Fixups[fixups:] {
					places[f.Symbol] += fmt.Sprintf("@%x %d %s%+d\n", int(x.Offset)-start, x.Kind, syms.names[x.Sym], x.Addend)
				}
			}
			for _, f := range tt.funcs {
				if code := codes[f.Symbol]; !bytes.Equal(g.Buf.Code[starts[f.Symbol]:][:len(code)], code) {
					t.Errorf("a function behind %s has changed its code", f.Symbol)
				}
			}
			compareListing(t, "listing_"+tt.name, tt.funcs, codes, places)
		})
	}
}

// updating says whether -update was given: it is the flag of the tests in the package itself.
func updating() bool { return flag.Lookup("update").Value.String() == "true" }

// compareListing compares the code of functions, and what is noted of them, with a golden
// file.
func compareListing(t *testing.T, name string, funcs []*lower.Func, codes map[string][]byte, places map[string]string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if updating() {
		var all []byte
		for _, f := range funcs {
			all = append(all, codes[f.Symbol]...)
		}
		lines := listing(t, all)
		var out strings.Builder
		for _, f := range funcs {
			n := len(codes[f.Symbol]) / 4
			fmt.Fprintf(&out, "%s:\n%s%s", f.Symbol, strings.Join(lines[:n], ""), places[f.Symbol])
			lines = lines[n:]
		}
		if err := os.WriteFile(path, []byte(out.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run the test with -update to write it)", err)
	}
	wantCode, wantPlaces, in := map[string][]string{}, map[string]string{}, ""
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSuffix(line, "\n")
		if symbol, isName := strings.CutSuffix(line, ":"); isName {
			in = symbol
			wantCode[in] = nil
		} else if strings.HasPrefix(line, "@") {
			wantPlaces[in] += line + "\n"
		} else {
			wantCode[in] = append(wantCode[in], line)
		}
	}
	for _, f := range funcs {
		got, want := words(codes[f.Symbol]), wantCode[f.Symbol]
		for i := range max(len(got), len(want)) {
			has, wants := "nothing", "nothing"
			if i < len(got) {
				has = got[i]
			}
			if i < len(want) {
				wants = want[i]
			}
			if code, _, _ := strings.Cut(wants, "\t"); has != code {
				t.Errorf("%s: instruction %d is %s, want %s", f.Symbol, i, has, wants)
				break
			}
		}
		if places[f.Symbol] != wantPlaces[f.Symbol] {
			t.Errorf("%s has the rules and the addresses\n%swant\n%s", f.Symbol, places[f.Symbol], wantPlaces[f.Symbol])
		}
	}
	if len(wantCode) != len(funcs) {
		t.Errorf("%s has %d functions, want %d", path, len(wantCode), len(funcs))
	}
}

// words returns the instructions of the code as numbers.
func words(code []byte) []string {
	var list []string
	for i := 0; i+4 <= len(code); i += 4 {
		list = append(list, fmt.Sprintf("%08x", binary.LittleEndian.Uint32(code[i:])))
	}
	return list
}

var (
	listedLine = regexp.MustCompile(`(?m)^\s*([0-9a-f]+): ([0-9a-f]{8})\s*\t(.*)$`)
	// target is where a jump goes, as an address in the file of the tool.
	target = regexp.MustCompile(`0x([0-9a-f]+) <.*>$`)
)

// listing returns a line for each instruction of the code: its number and its text.
func listing(t *testing.T, code []byte) []string {
	t.Helper()
	var in strings.Builder
	list := words(code)
	for _, w := range list {
		in.WriteString(".inst 0x" + w + "\n")
	}
	object := filepath.Join(t.TempDir(), "code.o")
	cmd := exec.Command("llvm-mc", "--filetype=obj", "--triple=aarch64", "-o", object)
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("llvm-mc: %v\n%s", err, out)
	}
	text, err := exec.Command("llvm-objdump", "-d", "-z", "--mattr=+aes,+sha2", object).Output()
	if err != nil {
		t.Fatalf("llvm-objdump: %v", err)
	}
	lines := listedLine.FindAllStringSubmatch(string(text), -1)
	if len(lines) != len(list) {
		t.Fatalf("llvm-objdump has %d instructions of %d:\n%s", len(lines), len(list), text)
	}
	var out []string
	number := func(hex string) int64 {
		n, err := strconv.ParseInt(hex, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, m := range lines {
		text := strings.TrimSpace(strings.ReplaceAll(m[3], "\t", " "))
		if to := target.FindStringSubmatch(text); to != nil {
			text = target.ReplaceAllString(text, fmt.Sprintf(".%+d", number(to[1])-number(m[1])))
		}
		out = append(out, m[2]+"\t"+text+"\n")
	}
	return out
}
