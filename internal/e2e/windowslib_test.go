package e2e

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// mingwCC is the C compiler of the programs that the libraries for Windows are linked with.
const mingwCC = "x86_64-w64-mingw32-gcc"

// windowsRunner returns what runs a program under Wine with the variables of v.
func windowsRunner(t *testing.T, v testutil.Variant) build.Runner {
	t.Helper()
	runner := testutil.Runner(t, windowsTarget)
	runner.Env = append(runner.Env, v.Env...)
	return runner
}

// TestLibrariesWindows is TestLibraries for Windows, under Wine: MinGW links the program of C
// with the import library of a shared one, or with the archive and what its header names.
// covers c: VR-3439 VR-3440 VR-3441
// covers native-windows: VR-3459
func TestLibrariesWindows(t *testing.T) {
	runner := windowsRunner(t, windowsVariant(t))
	compiler := testutil.BuildCompiler(t)
	t.Run("libraries", func(t *testing.T) {
		for _, way := range []struct {
			name  string
			flags []string
		}{
			{"gcc", []string{"-backend", "c"}},
			{"native", []string{"-backend", "native"}},
			{"gcc-release", []string{"-release"}},
			{"gcc-strict", []string{"-backend", "c", "-strict-c"}},
			{"clang", []string{"-cc", "clang"}},
			{"clang-release", []string{"-cc", "clang", "-release"}},
		} {
			for _, dir := range []string{"34.5-tally", "34.5-start"} {
				for _, kind := range build.LibraryKinds() {
					t.Run(dir+"/"+way.name+"-"+kind, func(t *testing.T) {
						t.Parallel()
						if strings.HasPrefix(way.name, "clang") {
							testutil.NeedCC(t, "clang")
						}
						flags := append([]string{"-target", windowsTarget}, way.flags...)
						tryLibrary(t, compiler, filepath.Join(libDir, dir), strings.TrimPrefix(dir, "34.5-"), kind, []string{mingwCC}, flags, nil, &other{runner: runner, target: windowsTarget})
					})
				}
			}
		}
	})
}

// TestLoadLibraryWindows: a program loads a shared library while it runs, by the name that -o
// gave it, which its import library has too. The library starts inside that call, once, and
// its functions may be called from another thread. A second build writes the same files.
// covers c: VR-3439 VR-3441
// covers native-windows: VR-3459
func TestLoadLibraryWindows(t *testing.T) {
	v := windowsVariant(t)
	compiler := testutil.BuildCompiler(t)
	for _, backend := range windowsBackends {
		t.Run(backend, func(t *testing.T) { loadLibrary(t, compiler, backend, v) })
	}
}

// loadLibrary is TestLoadLibraryWindows for one backend, with the variables of v.
func loadLibrary(t *testing.T, compiler, backend string, v testutil.Variant) {
	t.Helper()
	runner, out := windowsRunner(t, v), t.TempDir()
	made := map[string][]byte{}
	for _, dir := range []string{"one", "two"} {
		library := filepath.Join(out, dir, "libkeep, it.dll")
		if err := os.Mkdir(filepath.Dir(library), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(compiler, "build", "-lib", "shared", "-backend", backend, "-target", windowsTarget, "-keep", filepath.Join(out, "kept"), "-o", library, "./start")
		cmd.Dir, cmd.Env = filepath.Join(libDir, "34.5-start"), testutil.CompilerEnv(compiler)
		if text, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, text)
		}
		entries, err := os.ReadDir(filepath.Dir(library))
		if err != nil || len(entries) != 3 {
			t.Fatalf("the build made %v, %v", entries, err)
		}
		for _, name := range []string{"libkeep, it.dll", "libkeep, it.dll.a", "keep, it.h"} {
			data, err := os.ReadFile(filepath.Join(out, dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if first, second := made[name]; second && !bytes.Equal(first, data) {
				t.Errorf("a second build writes another %s", name)
			}
			made[name] = data
		}
	}
	if !bytes.Contains(made["libkeep, it.dll.a"], []byte("libkeep, it.dll\x00")) {
		t.Error("the import library does not have the name of the library")
	}
	// A start for each thread would fail, and Windows passes over a failure there: only the C says it.
	kept := filepath.Join(out, "kept")
	var inputs []string
	processAttach := false
	if err := filepath.WalkDir(kept, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(name) != ".c" {
			return err
		}
		inputs = append(inputs, name)
		data, err := os.ReadFile(name)
		processAttach = processAttach || bytes.Contains(data, []byte("if (reason == 1"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !processAttach {
		t.Errorf("DllMain does not ask for the reason in any of %v", inputs)
	}
	program := filepath.Join(out, "one", "load.exe")
	if text, err := exec.Command(mingwCC, "-std=c11", "-Wall", "-Wextra", "-Werror", "-o", program, windowsDir+"load/load.c").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	run := exec.Command("timeout", append([]string{"-k", "5", "600"}, runner.Start(program, "libkeep, it.dll").Args...)...)
	run.Env = append(append(os.Environ(), "START_LIBRARY=set"), runner.Env...)
	got, err := run.CombinedOutput()
	const want = `main of C
the variables of names
init of names
the variables of main
the first init of main
the second init of main, 0 arguments, set
the library is loaded
hello from  1
hello from  2
again: 1
hello from  3
`
	if text := strings.ReplaceAll(string(got), "\r\n", "\n"); err != nil || text != want {
		t.Errorf("%v\n%swant\n%s", err, text, want)
	}
	// In a console the library leaves the page alone, which a program sets.
	if out := runInTerminal(t, v, program, "libkeep, it.dll"); !strings.Contains(out, "the page of the console: 1252") {
		t.Errorf("the console shows\n%s", out)
	}
}

// namesOfDLL returns the names in the export table of a library for Windows.
func namesOfDLL(t *testing.T, library string) []string {
	t.Helper()
	f, err := pe.Open(library)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	at := func(address uint32) []byte {
		for _, s := range f.Sections {
			if address >= s.VirtualAddress && address < s.VirtualAddress+s.Size {
				data, err := s.Data()
				if err != nil {
					t.Fatal(err)
				}
				return data[address-s.VirtualAddress:]
			}
		}
		t.Fatalf("%s has nothing at %#x", library, address)
		return nil
	}
	header, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		t.Fatalf("%s is not for 64 bits", library)
	}
	// Of the table: how many names at 24, and where the list of their addresses is at 32.
	table := at(header.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_EXPORT].VirtualAddress)
	var names []string
	for i := range binary.LittleEndian.Uint32(table[24:]) {
		name, _, _ := bytes.Cut(at(binary.LittleEndian.Uint32(at(binary.LittleEndian.Uint32(table[32:])+4*i))), []byte{0})
		names = append(names, string(name))
	}
	return names
}
