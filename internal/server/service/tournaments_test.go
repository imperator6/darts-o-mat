package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

// quickTournament has games that the first dart, a D20, wins.
func quickTournament(format tournament.Format, playerIDs ...int64) tournament.Tournament {
	t := tournament.Tournament{
		Format:   format,
		Settings: game.Settings{Mode: game.ModeX01, Rules: &x01.Settings{StartScore: 40, OutMode: x01.OutModeSingle}},
	}
	for _, id := range playerIDs {
		t.Participants = append(t.Participants, tournament.Participant{PlayerID: id})
	}
	return t
}

var d20 = throw.Dart{Number: 20, Segment: dartboard.Double}

func TestRoundRobinTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	g1, err := s.CreateGuest(ctx, anna, "Gast 1")
	if err != nil {
		t.Fatal(err)
	}
	g2, err := s.CreateGuest(ctx, anna, "Gast 2")
	if err != nil {
		t.Fatal(err)
	}

	v, err := createTournament(ctx, s, anna, quickTournament(tournament.RoundRobin, anna.PlayerID, g1.ID, g2.ID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Tournament.ID
	if v.Started || len(v.State.Matches) != 0 {
		t.Fatalf("started %v with %d matches, want waiting for ben, no schedule before the draw", v.Started, len(v.State.Matches))
	}
	if _, err := s.StartMatch(ctx, anna, id, 0); !errors.Is(err, ErrNotReady) {
		t.Fatalf("start before ben accepted: %v, want ErrNotReady", err)
	}
	if inv, err := s.TournamentInvitations(ctx, ben); err != nil || len(inv) != 1 {
		t.Fatalf("ben's invitations: %v, %v", inv, err)
	}
	if v, err = acceptTournament(ctx, s, ben, id, nil); err != nil || !v.Started || !v.CanPlay {
		t.Fatalf("accept: ready %v can play %v, %v", v.Started, v.CanPlay, err)
	}

	// A player plays one match at a time: the first two matches have no player in common,
	// the third shares one with the first while that runs.
	if _, err := s.StartMatch(ctx, anna, id, 0); err != nil {
		t.Fatal(err)
	}
	busy := slices.IndexFunc(v.State.Matches, func(m tournament.Match) bool {
		return m.Index != 0 && slices.ContainsFunc(m.PlayerIDs[:], func(p int64) bool { return slices.Contains(v.State.Matches[0].PlayerIDs[:], p) })
	})
	if _, err := s.StartMatch(ctx, anna, id, busy); !errors.As(err, new(PlayerBusyError)) {
		t.Errorf("start a match of a player who plays another: %v, want PlayerBusyError", err)
	}
	if _, err := s.StartMatch(ctx, anna, id, 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("starting a running match again: %v, want ErrInvalid", err)
	}

	// The first player of each match wins with one dart, one match after the other.
	for _, m := range v.State.Matches {
		if m.Index != 0 { // started above
			// Ben may only start his own matches.
			starter := anna
			if m.PlayerIDs[0] == ben.PlayerID || m.PlayerIDs[1] == ben.PlayerID {
				starter = ben
			} else if _, err := s.StartMatch(ctx, ben, id, m.Index); !errors.Is(err, ErrForbidden) {
				t.Errorf("ben starts match %v: %v, want ErrForbidden", m.PlayerIDs, err)
			}
			if _, err := s.StartMatch(ctx, starter, id, m.Index); err != nil {
				t.Fatalf("%s starts match %v: %v", starter.Username, m.PlayerIDs, err)
			}
		}
		tv, err := s.Tournament(ctx, anna, id)
		if err != nil {
			t.Fatal(err)
		}
		gameID := tv.State.Matches[m.Index].Result.GameID
		// Ben enters his own darts, anna those of hers and her guests.
		actor := anna
		if gv, _ := s.Game(ctx, anna, gameID); *gv.Common().CurrentPlayerID == ben.PlayerID {
			actor = ben
		}
		if _, err := s.AddDart(ctx, actor, gameID, d20); err != nil {
			t.Fatalf("match %d: %v", m.Index, err)
		}
	}
	// The tournament is over at once, but its result counts only once its games are
	// completed: here by the players going on to another game (starting the next match
	// completed the earlier ones of its players).
	last := len(v.State.Matches) - 1
	if v, err = s.Tournament(ctx, anna, id); err != nil || !v.State.Over || v.State.Completed() || !v.State.Matches[last].Result.Unconfirmed {
		t.Fatalf("after the last darts: over %v, completed %v, %+v, %v; want over, open to corrections", v.State.Over, v.State.Completed(), v.State.Matches[last].Result, err)
	}
	if sums, _ := s.Stats(ctx, anna, stats.Filter{}); sums[0].X01.Tournaments != 0 {
		t.Errorf("a tournament that can still be corrected counts: %+v", sums[0].X01.Record)
	}
	for _, acc := range []account.Account{anna, ben} {
		if _, err := createGame(ctx, s, acc, x01Game(acc.PlayerID), nil); err != nil {
			t.Fatal(err)
		}
	}
	v, err = s.Tournament(ctx, anna, id)
	if err != nil {
		t.Fatal(err)
	}
	if !v.State.Completed() || v.State.WinnerID == nil || *v.State.WinnerID != v.State.Standings[0].PlayerID {
		t.Fatalf("completed %v winner %v, want completed with the leader of the table", v.State.Completed(), v.State.WinnerID)
	}
	// Looking at it stored that it is completed, so the check of a player's seat leaves it
	// out in SQL.
	if stored, _ := s.store.GetTournament(ctx, id); stored.CompletedAt == nil {
		t.Error("the completed tournament has no completed_at")
	}
	if left, _ := s.store.ListUnfinishedTournamentsByPlayer(ctx, anna.PlayerID); len(left) != 0 {
		t.Errorf("anna's unfinished tournaments = %d, want none", len(left))
	}
	played := 0
	for _, s := range v.Stats {
		played += s.X01.Games
	}
	if played != 12 {
		t.Errorf("tournament statistics count %d player games, want 6 matches × 2", played)
	}

	// Each of anna's players took part in one finished tournament.
	summaries, err := s.Stats(ctx, anna, stats.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	wins := 0
	for _, sum := range summaries {
		if sum.X01.Tournaments != 1 {
			t.Errorf("%s: %d tournaments, want 1", sum.Player.Name, sum.X01.Tournaments)
		}
		wins += sum.X01.TournamentWins
	}
	if winnerIsBen := *v.State.WinnerID == ben.PlayerID; wins != 1 && !winnerIsBen || wins != 0 && winnerIsBen {
		t.Errorf("anna's players won %d tournaments, winner %d", wins, *v.State.WinnerID)
	}
	// The result is stored now: reading it back gives the same.
	if rs, _ := s.store.ListTournamentResults(ctx, []int64{anna.PlayerID, ben.PlayerID}); len(rs) != 2 {
		t.Errorf("stored tournament results = %+v, want one per player", rs)
	}
	if ts, _ := s.store.ListTournamentsWithoutResults(ctx, anna.ID, anna.PlayerID); len(ts) != 0 {
		t.Errorf("tournaments without results = %d, want none: the stored one isn't loaded again", len(ts))
	}
	again, _ := s.Stats(ctx, anna, stats.Filter{})
	if again[0].X01.Tournaments != 1 || again[0].X01.TournamentWins != summaries[0].X01.TournamentWins {
		t.Errorf("second read: %+v, first %+v", again[0].X01.Record, summaries[0].X01.Record)
	}
}

func TestKnockoutTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	ids := []int64{anna.PlayerID}
	for _, name := range []string{"B", "C"} {
		g, err := s.CreateGuest(ctx, anna, name)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, g.ID)
	}
	v, err := createTournament(ctx, s, anna, quickTournament(tournament.Knockout, ids...), nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Tournament.ID
	// 3 players: seed 1 has a bye, 2 and 3 play, then the final.
	if _, err := s.StartMatch(ctx, anna, id, 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("starting a bye: %v, want ErrInvalid", err)
	}
	if _, err := s.StartMatch(ctx, anna, id, 2); !errors.Is(err, ErrInvalid) {
		t.Errorf("starting the final before its players are known: %v, want ErrInvalid", err)
	}
	semi, err := s.StartMatch(ctx, anna, id, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, semi.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	// The winner goes on at once. A correction before the final starts changes who it is.
	semiWinner := func() int64 {
		v, _ := s.Tournament(ctx, anna, id)
		return v.State.Matches[2].PlayerIDs[1]
	}
	if got := semiWinner(); got != semi.Game.PlayerIDs()[0] {
		t.Fatalf("final's second player %d, want the semi-final's winner %d", got, semi.Game.PlayerIDs()[0])
	}
	if _, err := s.UndoDart(ctx, anna, semi.Game.ID); err != nil {
		t.Fatal(err)
	}
	if got := semiWinner(); got != 0 {
		t.Errorf("after the correction the final has %d, want nobody yet", got)
	}
	if _, err := s.AddDart(ctx, anna, semi.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	// Starting the final completes the semi-final.
	final, err := s.StartMatch(ctx, anna, id, 2)
	if err != nil {
		t.Fatal(err)
	}
	if gv, _ := s.Game(ctx, anna, semi.Game.ID); !gv.Completed || gv.Game.CompletedAt == nil {
		t.Error("the semi-final isn't completed after the final started")
	}
	if final.Game.PlayerIDs()[0] != v.Tournament.PlayerIDs()[0] || final.Game.PlayerIDs()[1] != semi.Game.PlayerIDs()[0] {
		t.Errorf("final between %v, want seed 1 and the winner of the semi-final", final.Game.PlayerIDs())
	}
	if _, err := s.AddDart(ctx, anna, final.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	// The winner shows at once, and goes again if the last dart is taken back.
	if v, _ = s.Tournament(ctx, anna, id); !v.State.Over || v.State.Completed() {
		t.Errorf("after the final's last dart: over %v, completed %v; want over, open to corrections", v.State.Over, v.State.Completed())
	}
	if _, err := s.UndoDart(ctx, anna, final.Game.ID); err != nil {
		t.Fatal(err)
	}
	if v, _ = s.Tournament(ctx, anna, id); v.State.Over {
		t.Error("the tournament is still over after the final's last dart was taken back")
	}
	if _, err := s.AddDart(ctx, anna, final.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	// Going on to another tournament completes the final.
	if _, err := createTournament(ctx, s, anna, quickTournament(tournament.Knockout, ids...), nil); err != nil {
		t.Fatal(err)
	}
	if v, _ = s.Tournament(ctx, anna, id); !v.State.Completed() {
		t.Error("the tournament isn't completed after anna created another")
	}
	v, err = s.Tournament(ctx, anna, id)
	if err != nil {
		t.Fatal(err)
	}
	if !v.State.Over || *v.State.WinnerID != v.Tournament.PlayerIDs()[0] {
		t.Errorf("over %v winner %v, want seed 1", v.State.Over, v.State.WinnerID)
	}
	// The database records when each dart was thrown; the tournament lasts from the
	// first dart of its games to the last.
	if tm := v.Time; tm.Start.IsZero() || tm.End.Before(tm.Start) {
		t.Errorf("tournament played %v, want the times of its darts", tm)
	}
	if _, err := s.LeaveTournament(ctx, anna, id); !errors.Is(err, ErrInvalid) {
		t.Errorf("leaving a finished tournament: %v, want ErrInvalid", err)
	}
}

func TestSubscribeTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	// A player is in one tournament at a time: the other is of other players.
	ids := []int64{anna.PlayerID}
	for _, name := range []string{"B", "C", "D", "E", "F"} {
		g, err := s.CreateGuest(ctx, anna, name)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, g.ID)
	}
	ids, others := ids[:3], ids[3:]
	v, err := createTournament(ctx, s, anna, quickTournament(tournament.RoundRobin, ids...), nil)
	if err != nil {
		t.Fatal(err)
	}
	other, err := createTournament(ctx, s, anna, quickTournament(tournament.RoundRobin, others...), nil)
	if err != nil {
		t.Fatal(err)
	}

	changes, stop := s.SubscribeTournament(v.Tournament.ID)
	defer stop()
	pending := func() bool {
		select {
		case <-changes:
			return true
		default:
			return false
		}
	}

	otherGame, err := s.StartMatch(ctx, anna, other.Tournament.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, otherGame.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if pending() {
		t.Error("notified about another tournament")
	}

	game, err := s.StartMatch(ctx, anna, v.Tournament.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !pending() {
		t.Error("no notification after starting a match")
	}
	if _, err := s.AddDart(ctx, anna, game.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if !pending() {
		t.Error("no notification after a dart of one of its games")
	}
}

func TestSegmentTrainingTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	ids := []int64{anna.PlayerID}
	for _, name := range []string{"B", "C"} {
		guest, err := s.CreateGuest(ctx, anna, name)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, guest.ID)
	}
	competition := quickTournament(tournament.Knockout, ids...)
	competition.Settings = game.Settings{Mode: game.ModeSegmentTraining, Rules: &segmenttraining.Settings{Outer: true, Hits: 5}}
	tv, err := createTournament(ctx, s, anna, competition, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The first seed has a bye. In both matches the players hit every target,
	// so the starter wins on the second dart of their second turn.
	for _, index := range []int{1, 2} {
		v, err := s.StartMatch(ctx, anna, tv.Tournament.ID, index)
		if err != nil {
			t.Fatal(err)
		}
		starter := *v.Common().CurrentPlayerID
		for range 8 {
			aim, ok := v.Game.Aim(v.State)
			if !ok || aim.Segment != dartboard.Outer {
				t.Fatalf("expected outer single, got %+v", aim)
			}
			v, err = s.AddDart(ctx, anna, v.Game.ID, aim)
			if err != nil {
				t.Fatal(err)
			}
		}
		if winner := v.Common().WinnerID; winner == nil || *winner != starter {
			t.Fatalf("winner = %v, want starter %d", winner, starter)
		}
	}
	tv, err = s.Tournament(ctx, anna, tv.Tournament.ID)
	if err != nil {
		t.Fatal(err)
	}
	hits := 0
	for _, summary := range tv.Stats {
		hits += summary.SegmentTraining.Hits
	}
	if !tv.State.Over || hits != 16 {
		t.Errorf("over = %v, hits = %d, want true and 16", tv.State.Over, hits)
	}
}
