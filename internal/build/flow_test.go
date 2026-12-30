package build

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/native"
)

// flowOf builds the program of the directory with -flow and returns the file, as bytes
// and as a tree, and the output.
func flowOf(t *testing.T, opts Options) (text []byte, file flowFile, output string) {
	t.Helper()
	dir := t.TempDir()
	opts.Output, opts.Flow = filepath.Join(dir, "program"), filepath.Join(dir, "flow.json")
	opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion // for Checked
	res, err := Build(opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Diags.Len() > 0 {
		t.Fatal(diagnostics(t, res.Set, res.Diags))
	}
	text, err = os.ReadFile(opts.Flow)
	if err != nil {
		t.Fatal(err)
	}
	read := json.NewDecoder(bytes.NewReader(text))
	read.DisallowUnknownFields()
	if err := read.Decode(&file); err != nil {
		t.Fatal(err)
	}
	return text, file, opts.Output
}

// An instruction of the output, as objdump writes it.
type instruction struct {
	at   uint64
	text string
}

// machineCode returns the instructions of the output, by their addresses, in order. The
// relocation of an instruction in an object file stands behind it.
func machineCode(t *testing.T, output string, object bool) []instruction {
	t.Helper()
	return machineCodeBy(t, output, object, "objdump", "-M", "intel")
}

// machineCodeBy is machineCode with another program, which has the flags of objdump.
func machineCodeBy(t *testing.T, output string, object bool, tool string, flags ...string) []instruction {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not on this machine", tool)
	}
	out, err := exec.Command(tool, append(flags, "-d", "-r", "--no-show-raw-insn", output)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	var list []instruction
	lines := bufio.NewScanner(bytes.NewReader(out))
	lines.Buffer(nil, 1<<20)
	line := regexp.MustCompile(`^\s*([0-9a-f]+): *\t(.*)$`)
	target := regexp.MustCompile(`^(call|j[a-z]+)\s+(?:0x([0-9a-f]))?`) // the objdump of LLVM has a tab, and 0x
	for lines.Scan() {
		if strings.HasPrefix(lines.Text(), "Disassembly of section") && object && len(list) > 0 {
			break // the code of an assembly file, whose section starts at 0 too
		}
		m := line.FindStringSubmatch(lines.Text())
		if m == nil {
			if _, reloc, ok := strings.Cut(lines.Text(), " R_X86_64_"); ok && len(list) > 0 {
				list[len(list)-1].text += " reloc " + reloc
			}
			continue
		}
		at, err := strconv.ParseUint(m[1], 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, instruction{at, target.ReplaceAllString(m[2], "$1 $2")})
	}
	return list
}

// TestFlow: every address of the file of -flow is, in the machine code, the instruction
// that the file says, and no call and no jump back of a function is missing.
//
// covers: VR-1403 VR-2042 VR-2043 VR-2044 VR-2045 VR-2046 VR-2048
// covers native: VR-3250
func TestFlow(t *testing.T) {
	nativeOnly(t)
	for _, tt := range []struct {
		name      string
		opts      Options
		addresses string
	}{
		{"native", Options{Dir: testdata + "flow", Backend: BackendNative, Loader: Config{Layer: LayerSys}}, "executable"},
		{"checked", Options{Dir: testdata + "flow", Backend: BackendNative, Checked: true, Loader: Config{Layer: LayerSys}}, "executable"},
		{"over the C library", Options{Dir: testdata + "flow", Backend: BackendNative, Loader: Config{Layer: LayerLibc}}, "executable"},
		{"with the profile", Options{Dir: "../../testdata/run/31.5-stack", Backend: BackendNative, Loader: Config{Layer: LayerSys}}, "executable"},
		{"with functions of C", Options{Dir: "../../testdata/run/17.2-callback", Backend: BackendNative, Loader: Config{Layer: LayerLibc}}, "executable"},
		{"an object file", Options{Dir: freestandingDir(t), Backend: BackendNative, Target: TargetFreestanding}, "object"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Loader.Layer == LayerLibc {
				hosttest.LinuxAMD64(t, "the linker that gives the functions their addresses")
			}
			_, file, output := flowOf(t, tt.opts)
			if file.Version != 1 || file.Backend != BackendNative || file.Checked != tt.opts.Checked || file.Addresses != tt.addresses {
				t.Errorf("the head is %d %s %v %s", file.Version, file.Backend, file.Checked, file.Addresses)
			}
			code := machineCode(t, output, tt.addresses == "object")
			var calls, loops int
			for _, f := range file.Functions {
				if f.External {
					continue
				}
				checkFlow(t, f, code, tt.addresses == "object")
				calls += len(f.Calls)
				loops += len(f.Loops)
			}
			if calls < 20 || loops < 3 {
				t.Errorf("%d calls and %d loops in %d functions", calls, loops, len(file.Functions))
			}
			t.Logf("%d functions, %d calls, %d loops", len(file.Functions), calls, loops)
		})
	}
}

// checkFlow compares what the file says of one function with its instructions.
func checkFlow(t *testing.T, f flowFunc, code []instruction, object bool) {
	t.Helper()
	number := func(s string) uint64 {
		n, err := strconv.ParseUint(s, 0, 64)
		if err != nil {
			t.Errorf("%s: %q is no address", f.Name, s)
		}
		return n
	}
	start := number(f.Address)
	from, ok := slices.BinarySearchFunc(code, start, func(i instruction, at uint64) int { return int(int64(i.at) - int64(at)) })
	if !ok || f.Size == 0 {
		t.Errorf("%s: no instruction at its start %s, or no size", f.Name, f.Address)
		return
	}
	at := map[uint64]string{}
	found := map[uint64]bool{} // the calls and the jumps back of the machine code
	jump := regexp.MustCompile(`^j[a-z]+ +([0-9a-f]+)`)
	for _, i := range code[from:] {
		if i.at >= start+uint64(f.Size) {
			break
		}
		at[i.at] = i.text
		if strings.HasPrefix(i.text, "call") {
			found[i.at] = true
		}
		if m := jump.FindStringSubmatch(i.text); m != nil && number("0x"+m[1]) <= i.at {
			found[i.at] = true
		}
	}
	for _, c := range f.Calls {
		text := at[number(c.Address)]
		delete(found, number(c.Address))
		if !strings.HasPrefix(text, "call ") {
			t.Errorf("%s: at %s, for a call in line %d, stands %q", f.Name, c.Address, c.Line, text)
			continue
		}
		direct := c.Kind != flowByValue && c.Kind != flowByInterface
		if direct && len(c.To) != 1 {
			t.Errorf("%s: a call of one function has %v", f.Name, c.To)
			continue
		}
		if direct && !strings.Contains(text, "<"+c.To[0]+">") && !strings.Contains(text, "<"+c.To[0]+"@plt>") && (!object || !strings.Contains(text, "\t"+c.To[0]+"-0x4")) {
			t.Errorf("%s: at %s, for a call of %s, stands %q", f.Name, c.Address, c.To[0], text)
		}
		if !direct && strings.Contains(text, "<") {
			t.Errorf("%s: at %s, for a call through an address, stands %q", f.Name, c.Address, text)
		}
	}
	for _, l := range f.Loops {
		if at[number(l.Start)] == "" || len(l.Back) == 0 {
			t.Errorf("%s: the loop in line %d starts at %s, where no instruction starts, or has no jump back", f.Name, l.Line, l.Start)
		}
		for _, back := range l.Back {
			delete(found, number(back))
			m := jump.FindStringSubmatch(at[number(back)])
			if m == nil || number("0x"+m[1]) != number(l.Start) {
				t.Errorf("%s: at %s, for a jump back to %s, stands %q", f.Name, back, l.Start, at[number(back)])
			}
		}
	}
	for n := range found {
		t.Errorf("%s: the file does not have %q at %#x", f.Name, at[n], n)
	}
}

// TestFlowOfSource: the lines, the functions that may be called, the limits of the loops
// and the cycles, natively and through C, which has no addresses.
//
// covers: VR-2045 VR-2046 VR-2047 VR-2048 VR-3251
// covers c: VR-2049
func TestFlowOfSource(t *testing.T) {
	const none = -1
	loops := map[string][][2]int64{ // the line and the limit of each loop
		"main.ranges": {{41, 16}, {44, 4}, {45, 8}, {49, 4}, {52, none}, {55, none}, {58, none}},
		"main.counts": {{67, 10}, {70, 7}, {73, none}, {76, none}, {80, none}},
	}
	calls := map[string][]string{
		"main.calls": {
			"interface 32 main_counter_next_iface_1 main_fixed_next_iface_1", "value 32 main_add_value main_sub_value",
			"name 32 main_add", "name 31 main_last", "check 32 runtime_panicCheck",
		},
		"main.down":           {"name 91 main_down", "name 91 main_add"},
		"runtime.callHandler": {"name 66 runtime_defaultHandler"},
	}
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"native", Options{Backend: BackendNative, Loader: Config{Layer: LayerSys}}},
		{"checked", Options{Backend: BackendNative, Checked: true, Loader: Config{Layer: LayerSys}}},
		{"c", Options{Backend: BackendC}},
		{"c-release", Options{Backend: BackendC, Release: true}},
		{"c-strict", Options{Backend: BackendC, StrictC: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Backend == BackendNative {
				nativeOnly(t)
			} else {
				hosttest.NeedRuntime(t) // the program is one for this machine
			}
			tt.opts.Dir = testdata + "flow"
			text, file, _ := flowOf(t, tt.opts)
			if tt.opts.Backend == BackendC && (file.Addresses != "none" || bytes.Contains(text, []byte(`"0x`))) {
				t.Errorf("a file through C has addresses")
			}
			seen := 0
			for _, f := range file.Functions {
				if want, ok := loops[f.Name]; ok {
					seen++
					var got [][2]int64
					for _, l := range f.Loops {
						limit := int64(none)
						if l.Limit != nil {
							limit = *l.Limit
						}
						got = append(got, [2]int64{int64(l.Line), limit})
					}
					if !slices.Equal(got, want) {
						t.Errorf("%s: the loops are %v, want %v", f.Name, got, want)
					}
				}
				if want, ok := calls[f.Name]; ok {
					seen++
					var got []string
					for _, c := range f.Calls {
						got = append(got, fmt.Sprintf("%s %d %s", c.Kind, c.Line, strings.Join(c.To, " ")))
					}
					for _, w := range want {
						if !slices.Contains(got, w) {
							t.Errorf("%s: no call %q in %q", f.Name, w, got)
						}
					}
				}
				if f.Name == "main.down" && (f.File != "flow/main.vare" || f.Line != 87 || f.Symbol != "main_down") {
					t.Errorf("main.down is %s in %s:%d", f.Symbol, f.File, f.Line)
				}
			}
			if seen != len(loops)+len(calls) {
				t.Errorf("%d of the functions are in the file, want %d", seen, len(loops)+len(calls))
			}
			if !slices.ContainsFunc(file.Cycles, func(c []string) bool { return slices.Equal(c, []string{"main_down"}) }) {
				t.Errorf("the cycles are %v", file.Cycles)
			}
			again, _, output := flowOf(t, tt.opts)
			if !bytes.Equal(text, again) {
				t.Error("a second build writes another file")
			}
			tt.opts.Output, tt.opts.Validator, tt.opts.Version = filepath.Join(t.TempDir(), "program"), validatorOf(t, saysShown), testVersion
			if _, err := Build(tt.opts); err != nil {
				t.Fatal(err)
			}
			with, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			without, err := os.ReadFile(tt.opts.Output)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(with, without) {
				t.Error("the program is another one without -flow")
			}
		})
	}
	// Without a cycle the list is there, and empty.
	text, _, _ := flowOf(t, Options{Dir: "../../testdata/run/31.5-stack", Backend: BackendC})
	if !bytes.Contains(text, []byte(`"cycles": []`)) {
		t.Error("a program without a cycle does not say so")
	}
}

// TestFlowDocument: docs/qualification/FLOW.md has every field of the file and every kind
// of a call, and its example is one of the format.
//
// covers: VR-1925
func TestFlowDocument(t *testing.T) {
	text, err := os.ReadFile("../../docs/qualification/FLOW.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(text)
	for _, of := range []reflect.Type{reflect.TypeFor[flowFile](), reflect.TypeFor[flowFunc](), reflect.TypeFor[flowCall](), reflect.TypeFor[flowLoop]()} {
		for i := range of.NumField() {
			name, _, _ := strings.Cut(of.Field(i).Tag.Get("json"), ",")
			if name != "" && !regexp.MustCompile("(?m)^\\| [^|]*`"+name+"`").MatchString(doc) {
				t.Errorf("no line for the field %s of %s", name, of.Name())
			}
		}
	}
	for _, kind := range []string{flowByName, flowByValue, flowByInterface, flowByCheck, flowByBackend} {
		if !strings.Contains(doc, "`"+kind+"`: one") && !strings.Contains(doc, "`"+kind+"`: a call") {
			t.Errorf("no words for the kind %s", kind)
		}
	}
	_, example, _ := strings.Cut(doc, "```json\n")
	example, _, _ = strings.Cut(example, "```")
	var file flowFile
	read := json.NewDecoder(strings.NewReader(example))
	read.DisallowUnknownFields()
	if err := read.Decode(&file); err != nil || file.Version != flowVersion || len(file.Functions) != 2 {
		t.Errorf("the example is %+v, %v", file, err)
	}
	if first, _, _ := strings.Cut(doc[strings.Index(doc, "\n\n")+2:], "."); !strings.Contains(first, "no time in it") {
		t.Errorf("the document does not start with what the file does not have: %s", first)
	}
}

// TestFlowErrors: a file that cannot be written, and an output without the functions.
func TestFlowErrors(t *testing.T) {
	nativeOnly(t)
	dir := t.TempDir()
	opts := Options{Dir: testdata + "flow", Backend: BackendNative, Output: filepath.Join(dir, "x"), Flow: filepath.Join(dir, "none", "flow.json")}
	_, err := Build(opts)
	if meta := wantError(t, err, TagFlowWriteFailed, "Build->stackAsk.writeFlow->writeText->WriteFile->Output.create.FlowWriteFailed"); meta["file"] != opts.Flow {
		t.Errorf("the metadata is %v", meta)
	}

	opts.Flow = ""
	if _, err := Build(opts); err != nil {
		t.Fatal(err)
	}
	facts, _ := nativeFacts(t, testdata+"flow", runtime.GOARCH, false)
	opts.out = &Output{Name: opts.Output, Temp: opts.Output}
	f := &flowWriter{ask: &stackAsk{opts: opts}}
	for _, one := range facts.Funcs {
		one.Size++ // so none of the output is the function
		err = f.readAddresses(map[string]native.FuncFacts{one.Func.Symbol: one})
		break
	}
	wantError(t, err, TagFlowNoAddress, "flowWriter.readAddresses.FlowNoAddress")
	f.ask.opts.out.Temp = filepath.Join(dir, "none")
	wantError(t, f.readAddresses(nil), TagFlowNoAddress, "flowWriter.readAddresses.FlowNoAddress")
}
