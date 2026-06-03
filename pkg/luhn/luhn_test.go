package luhn

import (
	"testing"
)

func TestValid(t *testing.T) {
	tests := []struct {
		number string
		want   bool
	}{
		{"12345678903", true},
		{"12345678904", false},
		{"79927398713", true},
		{"79927398710", false},
		{"", true},
		{"abc", false},
	}
	for _, tt := range tests {
		t.Run(tt.number, func(t *testing.T) {
			if got := Valid(tt.number); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}
