package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// covers c: VR-3501
func TestCheckedInputs(t *testing.T) {
	const dir = "../../testdata/standalone/small"
	for _, tc := range []struct{ name, change, tag string }{
		{"accepted", "", ""},
		{"header", "chmod u+w support/shared.h; echo changed >>support/shared.h", tagCheckedInputChanged},
		{"unit", "chmod u+w main/value.c; echo changed >>main/value.c", tagCheckedInputChanged},
		{"removed", "unlink main/main.c", tagCheckedInputChanged},
		{"added", "touch main/extra.c", tagCheckedInputChanged},
		{"replaced", "unlink main/value.c; ln -s main.c main/value.c", tagCheckedInputChanged},
		{"layout", `echo changed >>"$3.units"`, tagCheckedInputChanged},
		{"lowered", `echo changed >>"$3"`, tagCheckedInputChanged},
		{"inventory", `chmod u+w "$5"; echo changed >>"$5"`, tagCheckedInputChanged},
		{"stale", "", TagValidatorFailed},
		{"compiler", "", tagCheckedInputChanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := driveC(t, dir)
			o.Jobs = 1
			o.Version, o.Checked = testVersion, true
			o.Cache = filepath.Join(t.TempDir(), "cache")
			record := filepath.Join(t.TempDir(), "record")
			t.Setenv("RECORD", record)
			t.Setenv("FAULT", tc.name)
			inspectCC(t, &o, `
for f in "$@"; do
 case "$f" in ./*.c)
  cmp "$f" "$RETAIN/$f"
  echo "$f" >>"$RECORD"
  if [ "$FAULT" = compiler ] && [ "$f" = ./main/value.c ]; then
   chmod u+w "$f"
   echo '/* changed */' >>"$f"
  fi
 esac
done`)
			show := saysShown
			if tc.name == "stale" {
				show = strings.Replace(show, `"$project"`, `"stale"`, 1)
			}
			o.Validator = validatorOf(t, `set -eu
cd "$(dirname "$5")"
cmp project.json "$RETAIN/project.json"
for f in support/*.h; do cmp "$f" "$RETAIN/$f"; done
`+show+"\n"+tc.change)
			if err := os.WriteFile(o.Output, []byte("previous"), 0700); err != nil {
				t.Fatal(err)
			}
			r, err := Build(o)
			if tc.tag != "" {
				route := "Build->cDriver.compile->cDriver.verifyInputs.CheckedInputChanged"
				if tc.tag == TagValidatorFailed {
					route = "Build->cDriver.compile->handedOver.validate.ValidatorFailed"
				}
				wantError(t, err, tc.tag, route)
				if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
					t.Fatalf("output left after %s: %v", tc.name, err)
				}
				if _, err := os.Stat(record); tc.name != "compiler" && !os.IsNotExist(err) {
					t.Fatalf("compiled invalid inputs: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(o.Cache); !os.IsNotExist(err) || r.Cached {
				t.Fatal("checked build used cache")
			}
			data, err := os.ReadFile(filepath.Join(o.Keep, checkedFile))
			if err != nil {
				t.Fatal(err)
			}
			var inv checkedInventory
			if err := json.Unmarshal(data, &inv); err != nil {
				t.Fatal(err)
			}
			if r.Validation == nil || r.Validation.Project != hashOf(data) {
				t.Fatal("validator did not bind the inventory")
			}
			var want []string
			for _, f := range inv.Files {
				got, err := os.ReadFile(filepath.Join(o.Keep, f.Path))
				if err != nil || hashOf(got) != f.Sum {
					t.Fatalf("input changed: %s (%v)", f.Path, err)
				}
				if strings.HasSuffix(f.Path, ".c") {
					want = append(want, "./"+f.Path)
				}
			}
			got, err := os.ReadFile(record)
			if err != nil || !slices.Equal(strings.Fields(string(got)), want) || !slices.Contains(want, "./main/value.c") || !slices.Contains(want, "./main/main.c") {
				t.Fatalf("compiled %s want %v (%v)", got, want, err)
			}
		})
	}
}
