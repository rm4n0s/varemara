package parser

import "testing"

func TestEven(t *testing.T) {
	if !Even(2) {
		t.Error("2 is not even")
	}
}
