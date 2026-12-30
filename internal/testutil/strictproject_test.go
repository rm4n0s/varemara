package testutil

import (
	"os"
	"path/filepath"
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
	}
}
