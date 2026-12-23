package view

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/caller"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func cueGame(mode game.Mode, rules game.Rules) game.Game {
	return game.Game{
		ID:           42,
		Settings:     game.Settings{Mode: mode, Rules: rules, Legs: 1, Sets: 1, RoundLimit: 100},
		Participants: []game.Participant{{PlayerID: 1}, {PlayerID: 2}},
	}
}

func cueView(t *testing.T, g game.Game, darts []throw.Dart) service.GameView {
	t.Helper()
	for i := range darts {
		darts[i].ID = int64(i + 1)
	}
	st, err := g.Play(darts)
	if err != nil {
		t.Fatal(err)
	}
	return service.GameView{Started: true, Game: g, State: st, Darts: darts}
}

func boardTag(t *testing.T, ctx context.Context, v service.GameView) string {
	t.Helper()
	var b strings.Builder
	if err := Board(v, "").Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	tag, _, _ := strings.Cut(b.String(), ">")
	if !strings.Contains(tag, `id="board"`) || strings.Contains(b.String(), "data-presentation") {
		t.Fatalf("unexpected board: %s", tag)
	}
	return tag
}

func checkCues(t *testing.T, v service.GameView, result, checkout string) string {
	t.Helper()
	ctx := caller.WithVoices(t.Context(), []caller.Voice{{ID: "test"}})
	tag := boardTag(t, ctx, v)
	for name, want := range map[string]string{
		"caller": result, "checkout": checkout, "game-id": "42", "sound-id": strconv.Itoa(len(v.Darts)),
	} {
		key := ` data-` + name + `="`
		if want == "" && strings.Contains(tag, key) || want != "" && !strings.Contains(tag, key+want+`"`) {
			t.Errorf("want data-%s %q, got %s", name, want, tag)
		}
	}
	return tag
}

func TestCallerX01(t *testing.T) {
	t.Parallel()
	rules := &x01.Settings{StartScore: 170, OutMode: x01.OutModeDouble}
	g := cueGame(game.ModeX01, rules)
	triple := throw.Dart{Number: 20, Segment: dartboard.Triple, PlayerID: 1}
	single := throw.Dart{Number: 20, Segment: dartboard.Single, PlayerID: 1}
	miss := throw.Dart{Segment: dartboard.Miss, PlayerID: 1}
	takeout := throw.Dart{Takeout: true}
	check := func(result, checkout string, darts ...throw.Dart) string {
		t.Helper()
		return checkCues(t, cueView(t, g, darts), result, checkout)
	}
	check("total.140", "checkout.170", triple, triple, single)
	check("total.0", "checkout.170", miss, miss, miss)
	if tag := check("", "", triple); !strings.Contains(tag, `data-dart="dart.t20"`) {
		t.Errorf("missing triple field in %s", tag)
	}
	check("", "", single)
	rules.StartScore = 169
	check("total.140", "", triple, triple, single)
	rules.StartScore = 180
	rules.OutMode = x01.OutModeMaster
	check("total.140", "checkout.180", triple, triple, single)
	rules.StartScore = 501
	check("total.180", "", triple, triple, triple)

	rules.StartScore, rules.OutMode = 50, x01.OutModeDouble
	g.BullOff = true
	check("", "", miss)
	g.BullOff = false
	g.Participants[0].BoardID = new(int64)
	check("total.20", "", single, miss, miss)
	check("", "checkout.50", single, miss, miss, takeout)
	check("bust", "", triple)
	check("", "checkout.50", triple, takeout)
	bull := throw.Dart{Number: 25, Segment: dartboard.Bullseye, PlayerID: 1}
	if tag := check("total.50", "", bull); !strings.Contains(tag, `data-sound="win"`) {
		t.Errorf("missing win effect: %s", tag)
	}
	g.Legs = 2
	check("total.50", "", bull)
	check("", "checkout.50", bull, takeout)
}

func TestCallerSilentVisits(t *testing.T) {
	t.Parallel()
	d := throw.Dart{Number: 20, Segment: dartboard.Single, PlayerID: 1}
	for _, g := range []game.Game{
		cueGame(game.ModeCricket, &cricket.Settings{Variant: cricket.VariantStandard}),
		cueGame(game.ModeFreeThrow, &freethrow.Settings{}),
		cueGame(game.ModeSegmentTraining, &segmenttraining.Settings{Any: true, Hits: 20}),
	} {
		checkCues(t, cueView(t, g, []throw.Dart{d, d, d}), "", "")
	}
}

func TestCallerEarlyClosure(t *testing.T) {
	t.Parallel()
	d := throw.Dart{Number: 20, Segment: dartboard.Triple, PlayerID: 1}
	takeout := throw.Dart{Takeout: true}
	for _, tc := range []struct {
		g     game.Game
		darts []throw.Dart
	}{
		{cueGame(game.ModeX01, &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}), []throw.Dart{d}},
		{cueGame(game.ModeCricket, &cricket.Settings{Variant: cricket.VariantStandard}), []throw.Dart{d, d}},
	} {
		tc.g.Participants[0].BoardID = new(int64)
		for _, close := range []throw.Dart{{Skip: true, PlayerID: 1}, takeout} {
			log := tc.darts
			checkCues(t, cueView(t, tc.g, log), "", "")
			log = append(log, close)
			checkCues(t, cueView(t, tc.g, log), "total.60", "")
			log = append(log, takeout)
			checkCues(t, cueView(t, tc.g, log), "", "")
		}
	}
}

func TestCallerBoardSize(t *testing.T) {
	t.Parallel()
	g := cueGame(game.ModeX01, &x01.Settings{StartScore: 170, OutMode: x01.OutModeDouble})
	g.Participants = append(g.Participants, game.Participant{PlayerID: 3}, game.Participant{PlayerID: 4})
	for _, n := range []int{250, 1000} {
		// Close the first visit after one dart so both logs end on a third dart.
		log := []throw.Dart{{Segment: dartboard.Miss, PlayerID: 1}, {Skip: true, PlayerID: 1}}
		for i := range n - 1 {
			log = append(log, throw.Dart{Segment: dartboard.Miss, PlayerID: int64((i/3+1)%4 + 1)})
		}
		v := cueView(t, g, log)
		tag := checkCues(t, v, "total.0", "checkout.170")
		plain := boardTag(t, t.Context(), v)
		for _, key := range []string{"data-game-id", "data-caller", "data-checkout"} {
			if strings.Contains(plain, key) {
				t.Errorf("unexpected %s without packs: %s", key, plain)
			}
		}
		added := len(tag) - len(plain)
		t.Logf("%d darts: %d extra bytes", n, added)
		if added <= 0 || added >= 200 {
			t.Errorf("unexpected caller size: %s", tag)
		}
	}
}
