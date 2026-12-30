package hosttest

import (
	"slices"
	"testing"
)

// TestOnLinux has sources that ask which machine they run on, and one that does not.
func TestOnLinux(t *testing.T) {
	tests := []struct{ src, want string }{
		{"var host = runtime.GOOS + runtime.GOARCH\n", "var host = \"linux\" + \"amd64\"\n\nvar _ = runtime.Version\n"},
		{"var n = runtime.NumCPU()\n", "var n = runtime.NumCPU()\n"},
		{"var x = myruntime.GOOS + runtime.GOOSE\n", "var x = myruntime.GOOS + runtime.GOOSE\n"},
	}
	for _, tt := range tests {
		if got := onLinux(tt.src); got != tt.want {
			t.Errorf("onLinux(%q) = %q, want %q", tt.src, got, tt.want)
		}
	}
}

// TestTestsThatCall has a call in a function inside a test, a function that is no
// test, a method, and a test that names the function without a call.
func TestTestsThatCall(t *testing.T) {
	const src = `package p

func TestDirect(t *testing.T) { mark(t); mark(t) }

func TestInside(t *testing.T) { t.Run("x", func(t *testing.T) { mark(t) }) }

func TestNone(t *testing.T) { _ = mark; other.mark(t) }

func TestOther(t *testing.T) { for range list(t) { } }

func helper(t *testing.T) { mark(t) }

func (s suite) TestMethod(t *testing.T) { mark(t) }
`
	got, err := testsThatCall([]string{"mark", "list"}, []byte(src))
	if err != nil || !slices.Equal(got, []string{"TestDirect", "TestInside", "TestOther"}) {
		t.Errorf("testsThatCall = %v, %v", got, err)
	}
	if _, err := testsThatCall([]string{"mark"}, []byte("no Go")); err == nil {
		t.Error("a file that is no Go has no error")
	}
}
