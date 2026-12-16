package docs

import (
	"os"
	"strings"
	"testing"
)

// TestPoolNestedGo: the documents that say what a task of a thread.Pool has of its own
// copies (SPEC §12.1, §26.12, GUIDE, AI_GUIDE T5, the comment of Pool.Go) also say that only
// the function given to Go is cloned: a literal that the task makes later and that uses only
// variables of the function around the task sees the originals, which is a data race when that
// function goes on. The two documents of examples carry a RIGHT and a WRONG one.
func TestPoolNestedGo(t *testing.T) {
	for _, tt := range []struct {
		file     string
		examples bool
	}{
		{"SPEC.md", false},
		{"GUIDE.md", true},
		{"AI_GUIDE.md", true},
		{"../std/thread/pool_hosted.vare", false},
	} {
		data, err := os.ReadFile(tt.file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if !strings.Contains(text, "is cloned, at the call of") || !strings.Contains(text, "sees the originals") {
			t.Errorf("%s does not say that only the function given to Go is cloned, at the call of Go, and that a literal that a task makes later sees the originals", tt.file)
		}
		if tt.examples && (!strings.Contains(text, "// RIGHT: k is a variable of the task") || !strings.Contains(text, "func nestedWrong(")) {
			t.Errorf("%s has no RIGHT and WRONG example of a task that gives a task", tt.file)
		}
	}
}
