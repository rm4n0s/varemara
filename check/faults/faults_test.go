package faults

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/x86"
)

const start = 0x1000

func decoded(t *testing.T, bytes string) ([]byte, []x86.Inst) {
	t.Helper()
	code, err := hex.DecodeString(strings.ReplaceAll(bytes, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	insts, err := x86.DecodeAll(code, start)
	if err != nil {
		t.Fatalf("% x: %v", code, err)
	}
	return code, insts
}

// TestAll makes the faults of every piece of code in testdata/faults.txt. Behind
// each stands what comes out: the kind, the number of the instruction, what it was
// and what it is, and all bytes.
func TestAll(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("testdata", "faults.txt"))
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, part := range strings.Split(string(text), "code ")[1:] {
		bytes, want, _ := strings.Cut(part, "\n")
		t.Run(bytes, func(t *testing.T) {
			code, insts := decoded(t, bytes)
			before := slices.Clone(code)
			got := ""
			for _, f := range All(code, start, insts) {
				kinds[f.Kind] = true
				got += fmt.Sprintf("\t%s: %d: %s: %s: % x\n", f.Kind, f.Index, f.Was, f.Is, f.Code)
			}
			if got != want {
				t.Errorf("the faults are\n%s", got)
			}
			if !slices.Equal(code, before) {
				t.Error("the right code has changed")
			}
		})
	}
	for _, k := range Kinds() {
		if !kinds[k] {
			t.Errorf("no code has a fault of the kind %q", k)
		}
		delete(kinds, k)
	}
	if len(kinds) > 0 {
		t.Errorf("Kinds does not have %v", kinds)
	}
}

// TestNoTarget gives code at the address 0, which is the number of an operand that
// has none: a jump leads there, and nothing else does.
func TestNoTarget(t *testing.T) {
	code, err := hex.DecodeString("48c7c005000000ffd0ebf5")
	if err != nil {
		t.Fatal(err)
	}
	insts, err := x86.DecodeAll(code, 0)
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, f := range All(code, 0, insts) {
		if f.Kind == "a jump to a neighbour" {
			list = append(list, f.Was+": "+f.Is)
		}
	}
	if !slices.Equal(list, []string{"jmp 0x0: jmp 0x7"}) {
		t.Errorf("%q", list)
	}
}

// TestEvery takes each n-th fault, from the first one on, and stops where the
// caller does.
func TestEvery(t *testing.T) {
	code, insts := decoded(t, "7403 55 5b c3 c9")
	all := All(code, start, insts)
	if len(all) != 10 {
		t.Fatalf("the code has %d faults", len(all))
	}
	for n := 1; n <= 11; n++ {
		var want []Fault
		for i := 0; i < len(all); i += n {
			want = append(want, all[i])
		}
		got := slices.Collect(Every(n, code, start, insts))
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("each %d-th: %v, want %v", n, got, want)
		}
	}
	for stop := 1; stop <= len(all); stop++ {
		count := 0
		for range Every(1, code, start, insts) {
			if count++; count == stop {
				break
			}
		}
		if count != stop {
			t.Errorf("%d faults came, and the caller took %d", count, stop)
		}
	}
}

// TestMove adds to numbers of every size, over their ends.
func TestMove(t *testing.T) {
	for _, c := range []struct {
		size int
		by   int64
		want string
	}{
		{1, 1, "00ffffffffffffff"}, {1, -1, "feffffffffffffff"},
		{2, 8, "0700ffffffffffff"}, {2, -8, "f7ffffffffffffff"},
		{4, 8, "07000000ffffffff"}, {4, -8, "f7ffffffffffffff"},
		{8, 8, "0700000000000000"}, {8, -8, "f7ffffffffffffff"},
	} {
		b := []byte{255, 255, 255, 255, 255, 255, 255, 255}
		move(b, c.size, c.by)
		if got := hex.EncodeToString(b); got != c.want {
			t.Errorf("%d bytes and %d: %s, want %s", c.size, c.by, got, c.want)
		}
	}
}
