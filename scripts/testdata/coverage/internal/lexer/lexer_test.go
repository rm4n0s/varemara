package lexer

import "testing"

func TestUpper(t *testing.T) {
	if !Upper('A') || Upper('a') {
		t.Error("Upper is wrong")
	}
}
