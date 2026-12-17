package service

import (
	"net/url"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

func lobbyOf(s game.Settings, t bool, f tournament.Format) OpenLobby {
	return OpenLobby{Settings: s, Tournament: t, Format: f}
}

func TestLobbyFilterMatch(t *testing.T) {
	t.Parallel()
	x501 := game.Settings{Mode: game.ModeX01, Legs: 3, Sets: 1, BullOff: true, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}
	x301 := game.Settings{Mode: game.ModeX01, Legs: 1, Sets: 2, TurnSeconds: 60, Rules: &x01.Settings{StartScore: 301, OutMode: x01.OutModeSingle}}
	clock := segmenttraining.ClockSettings()
	withoutBull := clock
	withoutBull.Bull = false
	atc := game.Settings{Mode: game.ModeSegmentTraining, Legs: 1, Sets: 1, Rules: &withoutBull}
	atcBull := game.Settings{Mode: game.ModeSegmentTraining, Legs: 1, Sets: 1, Rules: &clock}
	cricketStd := game.Settings{Mode: game.ModeCricket, Legs: 1, Sets: 1, Rules: &cricket.Settings{Variant: cricket.VariantStandard}}
	cricketTen := game.Settings{Mode: game.ModeCricket, Legs: 1, Sets: 1, Rules: &cricket.Settings{Variant: cricket.VariantStandard, FromTen: true}}
	segment := game.Settings{Mode: game.ModeSegmentTraining, Legs: 1, Sets: 1, Rules: &segmenttraining.Settings{Inner: true, Single: true, Outer: false, Double: true, Triple: false, Hits: 15}}

	tests := []struct {
		name   string
		filter LobbyFilter
		lobby  OpenLobby
		want   bool
	}{
		{"board only, wanted", LobbyFilter{BoardOnly: Yes}, OpenLobby{Settings: x501, BoardOnly: true}, true},
		{"board only, not wanted", LobbyFilter{BoardOnly: No}, OpenLobby{Settings: x501, BoardOnly: true}, false},
		{"empty filter", LobbyFilter{}, lobbyOf(x501, false, ""), true},
		{"single games only, a game", LobbyFilter{Format: FormatGame}, lobbyOf(x501, false, ""), true},
		{"single games only, a tournament", LobbyFilter{Format: FormatGame}, lobbyOf(x501, true, tournament.Knockout), false},
		{"knockout, a knockout", LobbyFilter{Format: "knockout"}, lobbyOf(x501, true, tournament.Knockout), true},
		{"knockout, a round robin", LobbyFilter{Format: "knockout"}, lobbyOf(x501, true, tournament.RoundRobin), false},
		{"knockout, a game", LobbyFilter{Format: "knockout"}, lobbyOf(x501, false, ""), false},
		{"mode", LobbyFilter{Mode: game.ModeSegmentTraining}, lobbyOf(x501, false, ""), false},
		{"start score", LobbyFilter{Rules: X01Filter{StartScore: 501}}, lobbyOf(x501, false, ""), true},
		{"other start score", LobbyFilter{Rules: X01Filter{StartScore: 301}}, lobbyOf(x501, false, ""), false},
		{"start score never fits Around the Clock", LobbyFilter{Rules: X01Filter{StartScore: 501}}, lobbyOf(atc, false, ""), false},
		{"bull at the end", LobbyFilter{Rules: SegmentTrainingFilter{Bull: Yes}}, lobbyOf(atcBull, false, ""), true},
		{"without the bull", LobbyFilter{Rules: SegmentTrainingFilter{Bull: No}}, lobbyOf(atcBull, false, ""), false},
		{"without skips", LobbyFilter{Rules: SegmentTrainingFilter{MultiplierSkips: No}}, lobbyOf(atc, false, ""), true},
		{"with skips", LobbyFilter{Rules: SegmentTrainingFilter{MultiplierSkips: Yes}}, lobbyOf(atc, false, ""), false},
		{"the bull never fits X01", LobbyFilter{Rules: SegmentTrainingFilter{Bull: No}}, lobbyOf(x501, false, ""), false},
		{"cricket variant", LobbyFilter{Rules: CricketFilter{Variant: cricket.VariantStandard}}, lobbyOf(cricketStd, false, ""), true},
		{"other cricket variant", LobbyFilter{Rules: CricketFilter{Variant: cricket.VariantCutThroat}}, lobbyOf(cricketStd, false, ""), false},
		{"cricket from ten", LobbyFilter{Rules: CricketFilter{FromTen: Yes}}, lobbyOf(cricketTen, false, ""), true},
		{"cricket from ten, a cricket from fifteen", LobbyFilter{Rules: CricketFilter{FromTen: Yes}}, lobbyOf(cricketStd, false, ""), false},
		{"cricket from fifteen, a cricket from ten", LobbyFilter{Rules: CricketFilter{FromTen: No}}, lobbyOf(cricketTen, false, ""), false},
		{"any cricket variant", LobbyFilter{Rules: CricketFilter{}}, lobbyOf(cricketStd, false, ""), true},
		{"the variant never fits X01", LobbyFilter{Rules: CricketFilter{}}, lobbyOf(x501, false, ""), false},
		{"segment type enabled", LobbyFilter{Rules: SegmentTrainingFilter{Inner: Yes, Single: Yes, Any: No, Outer: No, Double: Yes, Triple: No}}, lobbyOf(segment, false, ""), true},
		{"segment type disabled", LobbyFilter{Rules: SegmentTrainingFilter{Inner: No}}, lobbyOf(segment, false, ""), false},
		{"segment hits", LobbyFilter{Rules: SegmentTrainingFilter{Hits: 15}}, lobbyOf(segment, false, ""), true},
		{"other segment hits", LobbyFilter{Rules: SegmentTrainingFilter{Hits: 10}}, lobbyOf(segment, false, ""), false},
		{"segment filter never fits X01", LobbyFilter{Rules: SegmentTrainingFilter{Inner: Yes}}, lobbyOf(x501, false, ""), false},
		{"check-out", LobbyFilter{Rules: X01Filter{OutMode: x01.OutModeDouble}}, lobbyOf(x501, false, ""), true},
		{"other check-out", LobbyFilter{Rules: X01Filter{OutMode: x01.OutModeMaster}}, lobbyOf(x501, false, ""), false},
		{"legs", LobbyFilter{Legs: 3}, lobbyOf(x501, false, ""), true},
		{"other legs", LobbyFilter{Legs: 2}, lobbyOf(x501, false, ""), false},
		{"no sets", LobbyFilter{Sets: 1}, lobbyOf(x301, false, ""), false},
		{"sets", LobbyFilter{Sets: 2}, lobbyOf(x301, false, ""), true},
		{"with bull-off", LobbyFilter{BullOff: Yes}, lobbyOf(x501, false, ""), true},
		{"without bull-off", LobbyFilter{BullOff: No}, lobbyOf(x501, false, ""), false},
		{"all of it", LobbyFilter{Format: FormatGame, Mode: game.ModeX01, Rules: X01Filter{StartScore: 501, OutMode: x01.OutModeDouble}, Legs: 3, Sets: 1, BullOff: Yes}, lobbyOf(x501, false, ""), true},
	}
	for _, tt := range tests {
		if got := tt.filter.Match(tt.lobby); got != tt.want {
			t.Errorf("%s: Match = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestLobbyFilterApply(t *testing.T) {
	t.Parallel()
	a := OpenLobby{ID: 1, Settings: game.Settings{Mode: game.ModeX01, Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}}
	b := OpenLobby{ID: 2, Settings: game.Settings{Mode: game.ModeSegmentTraining, Legs: 1, Sets: 1, Rules: &segmenttraining.Settings{Any: true, Hits: 20}}}
	c := OpenLobby{ID: 3, Settings: a.Settings}
	all := []OpenLobby{a, b, c}

	if got := (LobbyFilter{}).Apply(all); len(got) != 3 {
		t.Errorf("no filter kept %d of 3", len(got))
	}
	got := LobbyFilter{Mode: game.ModeX01}.Apply(all)
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 3 {
		t.Errorf("X01 kept %+v, want 1 and 3 in their order", got)
	}
}

func TestLobbyFilterFromQuery(t *testing.T) {
	t.Parallel()
	q, _ := url.ParseQuery("format=round_robin&mode=x01&start_score=501&out_mode=double&legs=3&sets=2&bull_off=yes&form=yes")
	want := LobbyFilter{Format: "round_robin", Mode: game.ModeX01, Rules: X01Filter{StartScore: 501, OutMode: x01.OutModeDouble}, Legs: 3, Sets: 2, BullOff: Yes, Fits: true}
	if got := LobbyFilterFromQuery(q); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	// What means nothing is left out, so an old link still shows a list.
	q, _ = url.ParseQuery("format=chess&mode=poker&start_score=abc&out_mode=triple&legs=0&sets=999&bull_off=maybe&form=maybe")
	if got := LobbyFilterFromQuery(q); got.Active() {
		t.Errorf("nonsense made a filter: %+v", got)
	}
	if got := LobbyFilterFromQuery(url.Values{"format": {"game"}}); got.Format != FormatGame || !got.Active() {
		t.Errorf("single games: %+v", got)
	}
	if LobbyFilterFromQuery(nil).Active() {
		t.Error("no query made a filter")
	}

	// The settings of a mode count only with that mode, as the form shows them only then.
	q, _ = url.ParseQuery("mode=segment_training&bull=yes&multiplier_skips=no&start_score=501&out_mode=double")
	if got, want := LobbyFilterFromQuery(q), (LobbyFilter{Mode: game.ModeSegmentTraining, Rules: SegmentTrainingFilter{Bull: Yes, MultiplierSkips: No}}); got != want {
		t.Errorf("Around the Clock: got %+v, want %+v", got, want)
	}
	q, _ = url.ParseQuery("mode=cricket&variant=cut-throat&from_ten=yes&bull=yes")
	if got, want := LobbyFilterFromQuery(q), (LobbyFilter{Mode: game.ModeCricket, Rules: CricketFilter{Variant: cricket.VariantCutThroat, FromTen: Yes}}); got != want {
		t.Errorf("Cricket: got %+v, want %+v", got, want)
	}
	q, _ = url.ParseQuery("mode=cricket&variant=nonsense")
	if got, want := LobbyFilterFromQuery(q), (LobbyFilter{Mode: game.ModeCricket, Rules: CricketFilter{}}); got != want {
		t.Errorf("Cricket with a nonsense variant: got %+v, want %+v", got, want)
	}
	q, _ = url.ParseQuery("mode=segment_training&inner=yes&single=yes&any=no&outer=no&double=yes&triple=no&hits=15")
	if got, want := LobbyFilterFromQuery(q), (LobbyFilter{Mode: game.ModeSegmentTraining, Rules: SegmentTrainingFilter{Inner: Yes, Single: Yes, Any: No, Outer: No, Double: Yes, Triple: No, Hits: 15}}); got != want {
		t.Errorf("Segment training: got %+v, want %+v", got, want)
	}
	q, _ = url.ParseQuery("start_score=501&bull=yes")
	if got := LobbyFilterFromQuery(q); got.Active() {
		t.Errorf("settings of a mode without the mode made a filter: %+v", got)
	}
}

func TestCustomTrainingFilter(t *testing.T) {
	t.Parallel()
	rules := &segmenttraining.Settings{First: 10, Last: 15, Double: true, Bull: true, Order: segmenttraining.Ascending, Personal: true, AfterHits: 2, AllTargets: true, Hits: 10}
	lobby := lobbyOf(game.Settings{Mode: game.ModeSegmentTraining, Rules: rules}, false, "")
	q := url.Values{"mode": {"segment_training"}, "order": {"ascending"}, "first": {"10"}, "last": {"15"}, "personal": {"yes"}, "bull": {"yes"}, "all_targets": {"yes"}, "after_hits": {"2"}}
	if !LobbyFilterFromQuery(q).Match(lobby) {
		t.Fatal("matching training was excluded")
	}
	for key, other := range map[string]string{"first": "11", "last": "18", "after_hits": "round", "order": "random", "personal": "no", "all_targets": "no", "bull": "no", "hits": "10", "multiplier_skips": "yes"} {
		before := q.Get(key)
		q.Set(key, other)
		if LobbyFilterFromQuery(q).Match(lobby) {
			t.Errorf("matched %s=%s", key, other)
		}
		q.Set(key, before)
	}
	q.Set("after_hits", "02")
	if !LobbyFilterFromQuery(q).Match(lobby) {
		t.Error("padded step count did not match")
	}
	q = url.Values{"mode": {"segment_training"}, "order": {RandomTrainingOrder}, "after_hits": {"round"}}
	if LobbyFilterFromQuery(q).Match(lobby) {
		t.Error("explicit random order and round changes matched an ordered hit-based game")
	}
	unrestricted := LobbyFilterFromQuery(url.Values{"mode": {"segment_training"}})
	if !unrestricted.Match(lobby) {
		t.Error("unrestricted filter did not match the ordered hit-based game")
	}
	rules.Order, rules.AfterHits = "", 0
	if !LobbyFilterFromQuery(q).Match(lobby) {
		t.Error("explicit random order and round changes did not match their stored defaults")
	}
	if !unrestricted.Match(lobby) {
		t.Error("unrestricted filter did not match the stored defaults")
	}

	clock := segmenttraining.ClockSettings()
	clock.Hits = 10
	lobby.Settings.Rules = &clock
	q = url.Values{"mode": {"segment_training"}, "finish_sequence": {"yes"}}
	if !LobbyFilterFromQuery(q).Match(lobby) {
		t.Error("finish sequence filter did not match the preset")
	}
	q.Set("hits", "10")
	if LobbyFilterFromQuery(q).Match(lobby) {
		t.Error("finish sequence matched a hit-count goal")
	}
}
