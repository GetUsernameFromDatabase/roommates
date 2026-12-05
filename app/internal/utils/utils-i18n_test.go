package utils

import (
	"strings"
	"testing"

	"roommates/internal/locales"

	"github.com/invopop/ctxi18n"
)

func TestTUnescapesTextButNotArgs(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(t.Context(), "en")
	if err != nil {
		t.Fatal(err)
	}

	body := T(ctx, locales.LK_MailVerifyBody, `a\nb "c"`, "https://x/y")
	if !strings.HasPrefix(body, "Hi a\\nb \"c\",\n\n") {
		t.Fatalf("text newlines must be real, the username kept as is: %q", body)
	}

	if got := T(
		ctx,
		locales.LK_ActivityMemberJoinedYou,
		"Mari",
		"",
		"Someone",
	); got != "You joined the household" {
		t.Errorf("a text without verbs must ignore its args, got %q", got)
	}

	if got := unescapeJSON(`a&b\"c\\d`); got != `a&b"c\d` {
		t.Errorf("unescapeJSON = %q", got)
	}
	if got := unescapeJSON(`broken\`); got != `broken\` {
		t.Errorf("invalid escapes should be returned unchanged, got %q", got)
	}
}
