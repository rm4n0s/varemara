package testutil

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStrictInventory(t *testing.T) {
	for _, tc := range []struct{ list, route string }{
		{"../x.c", "StrictInventory"}, {"a.c\na.c", "StrictInventory"}, {"absent.c", "CReadFailed"}, {"a.h", "StrictInventory"}, {"bad.c", "TokenizeC.UnknownCCharacter"},
	} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "support"), 0700); err != nil {
			t.Fatal(err)
		}
		for path, text := range map[string]string{"support/strict.list": tc.list, "a.c": "int x;", "a.h": "#define bad 1\n", "bad.c": "int $x;"} {
			if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
		}
		_, err := ReadC(dir)
		route := "ReadC->readStrictUnits." + tc.route
		if tc.list == "bad.c" {
			route = "ReadC->readStrictUnits->" + tc.route
		}
		checkRoute(t, err, route)
		err = VisitC(dir, func([]CFile, int) { t.Fatal("visited invalid project") })
		checkRoute(t, err, "VisitC"+route[len("ReadC"):])
	}
}

// TestVisitC checks that only one expanded unit is live at a time, even
// when the first one needs a definition in a later one (SC-9, SC-11, SC-12).
func TestVisitC(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprintf("project=%t", project), func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, text string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			const decl = "int later(void);\n"
			first := decl
			if project {
				if err := os.Mkdir(filepath.Join(dir, "support"), 0700); err != nil {
					t.Fatal(err)
				}
				sum := sha256.Sum256([]byte("p.h"))
				g := fmt.Sprintf("VR_HEADER_%X", sum[:8])
				write("p.h", "#ifndef "+g+"\n#define "+g+"\n"+decl+"\n#endif\n")
				first = "#include <p.h>\n#include <p.h>\n"
				write("support/strict.list", "a.c\nb.c\np.h\n")
			}
			write("a.c", first+"int main(void) { return later(); }\n")
			write("b.c", first+"int later(void) { return 42; }\n")
			all, err := ReadC(dir)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			err = VisitC(dir, func(files []CFile, i int) {
				if project && len(files) != 1 {
					t.Fatalf("retained %d expanded units", len(files))
				}
				f := files[i]
				if count >= len(all) || f.Name != all[count].Name || !slices.Equal(f.Tokens, all[count].Tokens) {
					t.Fatalf("unexpected unit %d: %s", count, f.Name)
				}
				for _, findings := range [][]Finding{CheckDeclarations(files, i), CheckNames(files, i), CheckLibrary(files, i, Library{})} {
					if len(findings) != 0 {
						t.Errorf("%s: %v", f.Name, findings)
					}
				}
				count++
			})
			if err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("visited %d units", count)
			}
		})
	}
}

func TestVisitCReadFailure(t *testing.T) {
	dir := t.TempDir()
	visit := func([]CFile, int) { t.Fatal("unexpected file") }
	checkRoute(t, VisitC(dir, visit), "VisitC->ReadC.NoCFile")
	if err := os.MkdirAll(filepath.Join(dir, "support/strict.list"), 0700); err != nil {
		t.Fatal(err)
	}
	checkRoute(t, VisitC(dir, visit), "VisitC.CReadFailed")
}
