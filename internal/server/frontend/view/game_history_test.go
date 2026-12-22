package view

import (
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func TestHistoryPages(t *testing.T) {
	t.Parallel()
	for _, mode := range []game.Mode{game.ModeX01, game.ModeSegmentTraining, game.ModeCricket, game.ModeFreeThrow} {
		t.Run(string(mode), func(t *testing.T) {
			g := game.Game{ID: 7, Settings: service.DefaultSettings(mode), Participants: []game.Participant{{PlayerID: 1}, {PlayerID: 2}}}
			v := service.GameView{Game: g, Started: true, CanThrow: true, Mine: []int64{1, 2},
				Players: []player.Player{{ID: 1, Name: "Anna"}, {ID: 2, Name: "Ben"}}}
			for i := range 52 * 3 {
				v.Darts = append(v.Darts, throw.Dart{ID: int64(i + 1), PlayerID: int64(i/3%2 + 1), Segment: dartboard.Miss})
			}
			render := func(count, end int) string {
				t.Helper()
				page := v
				page.Darts = v.Darts[:count]
				st, err := g.Play(page.Darts)
				if err != nil {
					t.Fatal(err)
				}
				page.State = st
				var out strings.Builder
				if err := GameHistory(t.Context(), page, end).Render(t.Context(), &out); err != nil {
					t.Fatal(err)
				}
				return out.String()
			}
			const link = `hx-get="/games/7/darts/`
			check := func(html string, first, last int) {
				t.Helper()
				if strings.Count(html, link) != last-first+1 {
					t.Fatalf("want darts %d–%d, got %d links", first, last, strings.Count(html, link))
				}
				for id := first; id <= last; id++ {
					if !strings.Contains(html, link+strconv.Itoa(id)+`"`) {
						t.Fatalf("missing dart %d", id)
					}
				}
			}
			if strings.Contains(render(75, 0), "/history") {
				t.Fatal("one page needs no navigation")
			}
			live := render(154, 0)
			check(live, 82, 154)
			if !strings.Contains(live, `/history?end=27"`) || !strings.Contains(live, "…") {
				t.Fatal("missing older page or incomplete visit")
			}
			older := render(154, 27)
			check(older, 7, 81)
			if !strings.Contains(older, `/history?end=2"`) || !strings.Contains(older, `/history"`) || older != render(156, 27) {
				t.Fatal("older page must stay anchored and lead back to live")
			}
			check(render(156, 2), 1, 6)
			if render(154, 99) != live {
				t.Fatal("stale cursor after undo should resume live updates")
			}
		})
	}
}
