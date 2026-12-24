package frontcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestCoverageExampleTheLedgerMisses is the example of step 60.1 (SPEC §28.1): the packages of
// testdata/coverage/basic that have tests pass "varemara test", whose ledger asks only that each
// tag be asserted somewhere, while the inventory written by hand has routes that no test executed
// and routes that a test executed without asserting; "cant -routes" prints two of its routes,
// through store and through cache, as one line; and the model of tools/routes reads that
// inventory with those counts.
func TestCoverageExampleTheLedgerMisses(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := testutil.CompilerEnv(compiler)
	module := filepath.Join(repoRoot, "testdata", "coverage", "basic")
	text, err := os.ReadFile(filepath.Join(module, "inventory.txt"))
	if err != nil {
		t.Fatal(err)
	}
	gaps := inventoryGaps(text)
	if gaps.unexecuted == 0 || gaps.unasserted == 0 {
		t.Errorf("the inventory has %d routes that no test executed and %d that a test executed without asserting; want some of each", gaps.unexecuted, gaps.unasserted)
	}
	if gaps.createUser != 2 {
		t.Errorf("%d routes of the inventory print as UserService.CreateUser->Save.DiskFull, want 2", gaps.createUser)
	}

	out, err := run(env, module, compiler, "cant", "-routes", "./service", "UserService.CreateUser")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out.stdout), "UserService.CreateUser->Save.DiskFull\n"; out.exit != 0 || got != want {
		t.Errorf("cant -routes: exit code %d, stdout %q, want %q; stderr:\n%s", out.exit, got, want, out.stderr)
	}

	testutil.NeedRuntime(t)
	for _, pkg := range []string{"./store", "./service"} {
		out, err := run(env, module, compiler, "test", pkg)
		if err != nil {
			t.Fatal(err)
		}
		if out.exit != 0 {
			t.Errorf("varemara test %s: exit code %d, stdout:\n%s\nstderr:\n%s", pkg, out.exit, out.stdout, out.stderr)
		}
	}

	out, err = run(env, repoRoot, compiler, "test", "tools/routes/internal/model")
	if err != nil {
		t.Fatal(err)
	}
	if out.exit != 0 {
		t.Errorf("varemara test tools/routes/internal/model: exit code %d, stdout:\n%s\nstderr:\n%s", out.exit, out.stdout, out.stderr)
	}
}

// coverageGaps are what inventoryGaps counts.
type coverageGaps struct {
	unexecuted int // routes with no line "executed"
	unasserted int // routes with a line "executed" and no line "asserted"
	createUser int // routes whose steps print as UserService.CreateUser->Save.DiskFull
}

// inventoryGaps reads the routes of an inventory in the format of tools/routes/internal/model.
func inventoryGaps(text []byte) coverageGaps {
	var g coverageGaps
	route, executed, asserted := false, false, false
	end := func() {
		switch {
		case !route:
		case !executed:
			g.unexecuted++
		case !asserted:
			g.unasserted++
		}
	}
	for _, line := range strings.Split(string(text), "\n") {
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "\texecuted "):
			executed = true
		case strings.HasPrefix(line, "\tasserted "):
			asserted = true
		case strings.HasPrefix(line, "\t"):
		default:
			end()
			route = strings.HasPrefix(line, "error-route ") || strings.HasPrefix(line, "outcome-route ")
			executed, asserted = false, false
			if strings.HasPrefix(line, "error-route example.org/cov/service.UserService.CreateUser -> ") && strings.HasSuffix(line, ".Save : DiskFull") {
				g.createUser++
			}
		}
	}
	end()
	return g
}
