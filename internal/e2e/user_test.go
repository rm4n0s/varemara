package e2e

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCurrentUser compares the host account to Go without putting personal
// identifiers or paths in test reports, even when the fields disagree.
//
// covers: VR-3543
func TestCurrentUser(t *testing.T) {
	want, err := user.Current()
	if err != nil {
		t.Fatal("Go could not identify the process owner")
	}
	const program = `package main
import (
 "fmt"
 "os/user"
)
func main() {
 u,err:=user.Current()
 if err!=nil {panic("account unavailable")}
 defer u.Free()
 fmt.Printf("%s\x00%s\x00%s\x00%s\x00%s",u.Uid,u.Gid,u.Username,u.Name,u.HomeDir)
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte(program), 0o600); err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	for _, backend := range []string{"native", "c"} {
		t.Run(backend, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(compiler, "run", "-backend", backend, dir)
			cmd.Env = testutil.CompilerEnv(compiler)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("account program failed: %v", err)
			}
			fields := strings.Split(string(out), "\x00")
			if len(fields) != 5 {
				t.Fatal("wrong number of account fields")
			}
			for i, field := range []struct{ name, value string }{{"Uid", want.Uid}, {"Gid", want.Gid}, {"Username", want.Username}, {"Name", want.Name}, {"HomeDir", want.HomeDir}} {
				if fields[i] != field.value {
					t.Errorf("%s differs from Go", field.name)
				}
			}
		})
	}
}
