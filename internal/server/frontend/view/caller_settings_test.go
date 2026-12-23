package view

import (
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/server/caller"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
)

func TestCallerSettings(t *testing.T) {
	t.Parallel()
	voices := []caller.Voice{
		{ID: "joey", Name: "Joey", Language: "en"},
		{ID: "daniel", Name: "Daniel", Language: "de"},
	}
	for _, lang := range i18n.Supported {
		ctx := i18n.With(t.Context(), lang)
		text := T(ctx)
		for _, packs := range [][]caller.Voice{nil, voices} {
			var b strings.Builder
			page := Settings(account.Account{Username: "Sam", Admin: true}, player.Player{}, []player.Player{{ID: 7, Name: "Guest"}}, false, "", "")
			if err := page.Render(caller.WithVoices(ctx, packs), &b); err != nil {
				t.Fatal(err)
			}
			html := b.String()
			for _, path := range []string{"/settings/color", "/settings/email", "/settings/password", "/settings/invisible", "/guests/7/delete", "/admin", "/settings/delete"} {
				if !strings.Contains(html, path) {
					t.Errorf("missing %s", path)
				}
			}
			if strings.Contains(html, "/effects") || strings.Contains(html, "/settings/presentation") {
				t.Error("unexpected separate settings link")
			}
			for _, content := range []string{
				text.CallerHint(), text.EnableCaller(), text.CallerVoice(), text.CallerVolume(), text.CallerStorage(),
				`for="caller-enabled"`, `for="caller-voice"`, `for="caller-volume"`, `type="range"`,
				text.Percent(0.5), "Joey (English)", "Daniel (Deutsch)", "/static/caller-settings.js",
			} {
				if strings.Contains(html, content) != (len(packs) > 0) {
					t.Errorf("%s, %d packs: unexpected presence or absence of %q", lang, len(packs), content)
				}
			}
		}
	}
}
