package store

import (
	"context"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
)

// The settings of each mode are in a table of their own and come back with the game; a
// game that takes over the settings of another (a tournament's) shares the row.
func TestModeSettingsTables(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	create := func(s game.Settings) game.Game {
		g := game.Game{Settings: s, Participants: []game.Participant{{PlayerID: 1}, {PlayerID: 2}}}
		if err := st.CreateGame(ctx, &g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	base := game.Settings{Legs: 1, Sets: 1}
	a := create(game.Settings{Mode: game.ModeX01, Legs: base.Legs, Sets: base.Sets, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}})
	b := create(game.Settings{Mode: game.ModeAroundTheClock, Legs: base.Legs, Sets: base.Sets, Rules: &aroundtheclock.Settings{Bull: true}})
	c := create(game.Settings{Mode: game.ModeCricket, Legs: base.Legs, Sets: base.Sets, Rules: &cricket.Settings{Variant: cricket.VariantCutThroat, FromTen: true}})
	d := create(game.Settings{Mode: game.ModeFreeThrow, Legs: base.Legs, Sets: base.Sets, Rules: &freethrow.Settings{}})
	training := segmenttraining.Settings{
		Inner: true, Single: true, Any: true, Double: true, Hits: 15,
		First: 3, Last: 17, Order: segmenttraining.Descending, Personal: true,
		AfterHits: 2, Bull: true, MultiplierSkips: true,
	}
	e := create(game.Settings{Mode: game.ModeSegmentTraining, Legs: base.Legs, Sets: base.Sets, Rules: &training})
	shared := create(a.Settings) // takes over a's row

	for _, tt := range []struct {
		id   int64
		want func(g game.Game) bool
	}{
		{a.ID, func(g game.Game) bool { r, ok := g.Rules.(*x01.Settings); return ok && r.StartScore == 501 }},
		{b.ID, func(g game.Game) bool { r, ok := g.Rules.(*aroundtheclock.Settings); return ok && r.Bull }},
		{c.ID, func(g game.Game) bool {
			r, ok := g.Rules.(*cricket.Settings)
			return ok && r.Variant == cricket.VariantCutThroat && r.FromTen && g.Discipline == game.CricketFromTen
		}},
		{d.ID, func(g game.Game) bool { _, ok := g.Rules.(*freethrow.Settings); return ok && g.SettingsID != 0 }},
		{e.ID, func(g game.Game) bool {
			r, ok := g.Rules.(*segmenttraining.Settings)
			return ok && *r == training
		}},
		{shared.ID, func(g game.Game) bool {
			r, ok := g.Rules.(*x01.Settings)
			return ok && r.StartScore == 501 && g.SettingsID == a.SettingsID
		}},
	} {
		g, err := st.GetGame(ctx, tt.id)
		if err != nil {
			t.Fatal(err)
		}
		if !tt.want(g) {
			t.Errorf("game %d read back with settings %+v", tt.id, g.Rules)
		}
	}
}

// A game that is deleted takes its settings row along, unless another game still uses it.
func TestDeletingAGameDeletesItsSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	create := func(s game.Settings) game.Game {
		g := game.Game{Settings: s, Participants: []game.Participant{{PlayerID: 1, Status: game.InvitationAccepted}, {PlayerID: 2}}}
		if err := st.CreateGame(ctx, &g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	rows := func() int64 {
		n, err := databaseOf(st).X01.Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return int64(n)
	}
	a := create(game.Settings{Mode: game.ModeX01, Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}})
	b := create(a.Settings)
	// The one who accepted leaves: nobody is left, the game is deleted.
	for _, g := range []game.Game{a, b} {
		_ = st.RemoveParticipant(ctx, g.ID, 1)
		if g.ID == a.ID && rows() != 1 {
			t.Fatalf("the row went while a game still uses it: %d rows", rows())
		}
	}
	if rows() != 0 {
		t.Errorf("%d settings rows left, want none", rows())
	}
}
