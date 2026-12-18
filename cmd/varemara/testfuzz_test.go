package main

import (
	"reflect"
	"testing"
)

// TestParseFuzzList: what the program of the tests writes for -fuzz-list.
func TestParseFuzzList(t *testing.T) {
	for _, tt := range []struct {
		name, text string
		pkg        string
		names      []string
	}{
		{"two functions", "package example.org/x\nFuzzA\nFuzzB\n", "example.org/x", []string{"FuzzA", "FuzzB"}},
		{"none", "package p\n", "p", nil},
		{"nothing", "", "", nil},
		{"blank lines", "\npackage p\n\nFuzzA\n\n", "p", []string{"FuzzA"}},
	} {
		pkg, names := parseFuzzList(tt.text)
		if pkg != tt.pkg || !reflect.DeepEqual(names, tt.names) {
			t.Errorf("%s: %q, %v; want %q, %v", tt.name, pkg, names, tt.pkg, tt.names)
		}
	}
}

// TestCheckFuzzTime: a time above 0, or a number of runs above 0 and an x.
func TestCheckFuzzTime(t *testing.T) {
	for span, ok := range map[string]bool{"10s": true, "1m30s": true, "250ms": true, "1x": true, "1000x": true,
		"": false, "0s": false, "-1s": false, "soon": false, "0x": false, "-3x": false, "x": false, "1.5x": false, "10": false} {
		if err := checkFuzzTime(span); (err == nil) != ok {
			t.Errorf("checkFuzzTime(%q) = %v, want ok %v", span, err, ok)
		}
	}
}

// TestFuzzToolIsInternal: the row of the tool is in the table, and no user can call it:
// "varemara fuzz" is an unknown command, and "varemara dev tool fuzz" still builds it.
func TestFuzzToolIsInternal(t *testing.T) {
	row, ok := lookupTool(tools, "fuzz")
	if !ok || !row.internal || row.dir != "fuzz" {
		t.Fatalf("lookupTool(fuzz) = %v, %v", row, ok)
	}
	for _, name := range []string{"fmt", "vet", "doc"} {
		if row, ok := lookupTool(tools, name); !ok || row.internal {
			t.Errorf("%s: %v, %v", name, row, ok)
		}
	}
	if _, found, err := runTool(tools, "fuzz", nil, nil, nil); found || err != nil {
		t.Errorf("runTool(fuzz) found a command for a user: %v, %v", found, err)
	}
}
