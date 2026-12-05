package services

import (
	"strings"
	"testing"
)

func TestValidReaction(t *testing.T) {
	t.Parallel()
	for emoji, want := range map[string]bool{
		"👍":                     true,
		"1️⃣":                   true,
		"👨‍👩‍👧":                 true,
		"❤️":                    true,
		"":                      false,
		"a":                     false,
		"ok":                    false,
		"👍 ":                    false,
		"👍\n":                   false,
		"<b>👍":                  false,
		"1":                     false,
		"#":                     false,
		"\xff":                  false,
		strings.Repeat("👍", 17): false,
		strings.Repeat("👍", 16): true,
	} {
		if got := validReaction(emoji); got != want {
			t.Errorf("validReaction(%q) = %v, want %v", emoji, got, want)
		}
	}
}
