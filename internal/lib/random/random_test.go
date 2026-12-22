package random

import "testing"

func TestNewRandomString(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{"length 6", 6},
		{"length 10", 10},
		{"length 0", 0},
		{"length 1", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewRandomString(tt.length)

			if len(got) != tt.length {
				t.Errorf("NewRandomString(%d) length = %d, want %d", tt.length, len(got), tt.length)
			}
		})
	}
}

func TestNewRandomStringUnique(t *testing.T) {
	a := NewRandomString(10)
	b := NewRandomString(10)

	if a == b {
		t.Errorf("expected different strings, got %q and %q", a, b)
	}
}