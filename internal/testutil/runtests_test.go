package testutil

import "testing"

func TestMissingLine(t *testing.T) {
	const report = "--- FAIL: TestA (0.00s)\n    a_test.vare:3: one\n    a_test.vare:4: two\r\n--- FAIL: TestB (0.00s)\nFAIL\n"
	tests := []struct {
		name string
		want []string
		miss string
	}{
		{"no lines", nil, ""},
		{"every line", []string{"--- FAIL: TestA (0.00s)", "    a_test.vare:3: one", "    a_test.vare:4: two", "--- FAIL: TestB (0.00s)", "FAIL"}, ""},
		{"some lines, in their order", []string{"    a_test.vare:3: one", "FAIL"}, ""},
		{"a line that is not there", []string{"--- FAIL: TestC (0.00s)"}, "--- FAIL: TestC (0.00s)"},
		{"a part of a line", []string{"a_test.vare:3: one"}, "a_test.vare:3: one"},
		{"two lines in the other order", []string{"FAIL", "--- FAIL: TestA (0.00s)"}, "--- FAIL: TestA (0.00s)"},
		{"a line twice, and once in the report", []string{"FAIL", "FAIL"}, "FAIL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := missingLine(tt.want, report); got != tt.miss {
				t.Errorf("missingLine = %q, want %q", got, tt.miss)
			}
		})
	}
}

func TestNonEmptyLines(t *testing.T) {
	if got := nonEmptyLines(nil); got != nil {
		t.Errorf("no data: %q, want nil", got)
	}
	got := nonEmptyLines([]byte("one\n\n  two\n   \nthree"))
	if len(got) != 3 || got[0] != "one" || got[1] != "  two" || got[2] != "three" {
		t.Errorf("lines: %q", got)
	}
}

func TestTimeLimit(t *testing.T) {
	tests := []struct {
		dir  string
		want string
	}{
		{"../../std/net/http", "600"},
		{"../../std/net/http/httptest", "600"},
		{"../../std/net/http/httputil", "600"},
		{"../../examples/http", "600"},
		{"../../std/net/http/internal/http2", "600"},
		{"../../std/net/http/internal/httpcommon", "600"},
		{"../../std/net/http/cookiejar", "600"},
		{"../../std/encoding/xml", "600"},
		{"../../std/html/template", "600"},
		{"../../std/text/template", "300"},
		{"../../std/net/http/httptrace", "300"},
		{"../../std/image/png", "300"},
		{"../../std/internal/http2", "300"},
		{"../../std/net/http/internal", "300"},
		{"../../std/net", "300"},
		{"../../std/crypto/tls", "300"},
		{"../../testdata/vtest/http", "300"},
	}
	for _, tt := range tests {
		if got := timeLimit(tt.dir); got != tt.want {
			t.Errorf("timeLimit(%q) = %s, want %s", tt.dir, got, tt.want)
		}
	}
}
