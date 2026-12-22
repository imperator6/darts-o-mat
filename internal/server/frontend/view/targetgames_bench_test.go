package view

import (
	"fmt"
	"io"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func BenchmarkTargetGames(b *testing.B) {
	clock := segmenttraining.ClockSettings()
	settings := []game.Settings{
		{Mode: game.ModeSegmentTraining, Rules: &clock},
		{Mode: game.ModeSegmentTraining, Rules: &segmenttraining.Settings{Any: true, Hits: 20, Order: segmenttraining.Ascending}},
	}
	for _, s := range settings {
		for _, rounds := range []int{2, 100} {
			b.Run(fmt.Sprintf("%s/%d-rounds", game.DisciplineOf(s.Mode, s.Rules), rounds), func(b *testing.B) {
				g := game.Game{ID: 1, Settings: s.WithDefaults(), Participants: []game.Participant{{PlayerID: 1}, {PlayerID: 2}}}
				g.Legs = 2 // The second leg is still available at the round limit.
				var darts []throw.Dart
				for round := 1; round <= rounds; round++ {
					for _, id := range g.PlayerIDs() {
						for dart := range 3 {
							d := throw.Dart{ID: int64(len(darts) + 1), PlayerID: id, Segment: dartboard.Miss}
							if round <= 2 && dart == 0 {
								d.Number, d.Segment = uint8(round), dartboard.Outer
							}
							darts = append(darts, d)
						}
					}
				}
				state, err := g.Play(darts)
				if err != nil {
					b.Fatal(err)
				}
				v := service.GameView{
					Game: g, State: state, Darts: darts, Started: true, CanThrow: true,
					Mine: []int64{1, 2}, Players: []player.Player{{ID: 1, Name: "Anna"}, {ID: 2, Name: "Ben"}},
				}
				b.Run("replay", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if _, err := g.Play(darts); err != nil {
							b.Fatal(err)
						}
					}
				})
				b.Run("render", func(b *testing.B) {
					// Keep the full history for comparisons with earlier renderers.
					b.ReportAllocs()
					ctx := WithKeypad(b.Context(), true)
					for b.Loop() {
						if err := scores(v, "", nil, false, len(darts)).Render(ctx, io.Discard); err != nil {
							b.Fatal(err)
						}
					}
				})
				b.Run("paged", func(b *testing.B) {
					b.ReportAllocs()
					ctx := WithKeypad(b.Context(), true)
					for b.Loop() {
						if err := Board(v, "").Render(ctx, io.Discard); err != nil {
							b.Fatal(err)
						}
					}
				})
			})
		}
	}
}
