package bridge

import "testing"

func TestPreventHighlight(t *testing.T) {
	for _, tt := range []struct{ name, want string }{
		{"", ""},
		{"Alice", "A\u200Blice"},
		{"ÿnérant", "ÿ\u200Bnérant"},
		{"猫", "猫\u200B"},
		{"🌙star", "🌙\u200Bstar"},
	} {
		if got := preventHighlight(tt.name); got != tt.want {
			t.Errorf("preventHighlight(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
