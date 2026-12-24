package deep

import "testing"

func TestSum(t *testing.T) {
	if got := Sum(4); got != 6 {
		t.Errorf("Sum(4) = %d", got)
	}
}
