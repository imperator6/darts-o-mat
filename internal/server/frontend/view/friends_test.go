package view

import (
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

// The same view must pick up the language of each render, including in the
// nested panel and badge, and keep user input as text across both renderers.
func TestFriends(t *testing.T) {
	t.Parallel()
	list := service.FriendList{
		Friends: []service.Friend{
			{AccountID: 42, Name: "A <B>", Username: "alice", Presence: service.PresencePlaying},
		},
	}
	page := Friends("bob", list, "", "Saved & sent")
	for _, lang := range []i18n.Lang{i18n.English, i18n.German} {
		ctx := i18n.With(t.Context(), lang)
		var b strings.Builder
		if err := page.Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		texts := T(ctx)
		for _, want := range []string{
			texts.YourFriends(), texts.PresencePlaying(), texts.Remove(),
			`action="/friends/42/remove"`, `A &lt;B&gt;`, `@alice`, `Saved &amp; sent`,
		} {
			if !strings.Contains(b.String(), want) {
				t.Errorf("%s: missing %q", lang, want)
			}
		}
	}
}
