package calc

import "testing"

func TestCalc(t *testing.T) {
	for _, tt := range []struct{ x, limit, want int }{{1, 5, 1}, {9, 5, 5}, {-3, -4, -4}, {5, 6, 5}} {
		if got := Clamp(tt.x, tt.limit); got != tt.want {
			t.Errorf("Clamp(%d, %d) = %d, want %d", tt.x, tt.limit, got, tt.want)
		}
	}
	if got := Double(4); got != 8 {
		t.Errorf("Double(4) = %d", got)
	}
	if Most != 255 {
		t.Errorf("Most = %d", Most)
	}
}
