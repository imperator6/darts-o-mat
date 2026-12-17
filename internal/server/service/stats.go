package service

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
)

// HeatDarts is how many of a player's most recent camera darts the heatmap shows (of one
// mode, if the heatmap is narrowed down to it, and of the filter's discipline).
const HeatDarts = 5000

// Stats returns the statistics of the account's player and its guests over all completed
// games and finished tournaments, the ones they left themselves (stats.Quit), and where their
// darts hit the board, narrowed down by the filter (see stats.Filter). The heatmap and the
// thumbs belong to the player, so they are the same against people and against bots.
//
// Once a game is completed nothing about it changes anymore, so its result per player
// is stored (stats.Result) the first time it is seen here and added up from then on;
// only games that aren't stored yet or need their new target breakdown filled are replayed.
// Games that are over but not completed (a dart could still be corrected) don't count yet.
func (s *Service) Stats(ctx context.Context, acc account.Account, filter stats.Filter) ([]stats.Summary, error) {
	players, err := s.store.ListPlayers(ctx, acc.ID, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	summaries := make([]stats.Summary, len(players))
	ids := make([]int64, len(players))
	for i, p := range players {
		summaries[i].Player = p
		ids[i] = p.ID
		points, err := s.store.ListPositions(ctx, p.ID, filter.Mode, filter.Discipline, HeatDarts)
		if err != nil {
			return nil, err
		}
		summaries[i].Heat = stats.NewHeat(points)
	}

	reputations, err := s.store.Reputations(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range summaries {
		summaries[i].Reputation = reputations[summaries[i].Player.ID]
	}
	quits, err := s.store.ListQuits(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, q := range quits {
		if !filter.CountsQuit(q) {
			continue
		}
		for i := range summaries {
			if summaries[i].Player.ID == q.PlayerID {
				summaries[i].AddQuit(q)
			}
		}
	}

	games, err := s.store.ListGamesWithoutResults(ctx, acc.ID, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	for _, g := range games {
		// A game without a winner has no results: replaying one, which may have gone on for
		// hundreds of darts, would be for nothing (and it would be replayed on every visit).
		if g.Mode.NoWinner() {
			continue
		}
		darts, err := s.store.ListDarts(ctx, g.ID)
		if err != nil {
			return nil, err
		}
		state, err := g.PlayForStats(darts)
		if err != nil {
			return nil, err
		}
		if !g.Completed(darts, state.Common(), s.now()) {
			continue
		}
		added := stats.ResultsOf(g, state)
		if err := s.store.AddResults(ctx, added); err != nil {
			return nil, err
		}
	}
	results, err := s.store.ListResults(ctx, ids)
	if err != nil {
		return nil, err
	}
	if filter.ShowsTargetTraining() {
		if err := s.backfillTargetAttempts(ctx, results, filter); err != nil {
			return nil, err
		}
	}
	for _, r := range results {
		for i := range summaries {
			if summaries[i].Player.ID == r.PlayerID {
				if filter.Counts(r) {
					summaries[i].AddResult(r)
				}
				if filter.CountsTargetAttempts(r) {
					summaries[i].AddTargetAttempts(r)
				}
				break
			}
		}
	}
	// Finished tournaments: stored like the games, once all their matches are completed.
	tournamentResults, err := s.store.ListTournamentResults(ctx, ids)
	if err != nil {
		return nil, err
	}
	tournaments, err := s.store.ListTournamentsWithoutResults(ctx, acc.ID, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	for _, t := range tournaments {
		v, err := s.tournamentView(ctx, acc, t)
		if err != nil {
			return nil, err
		}
		if !v.State.Completed() {
			continue
		}
		var added []stats.TournamentResult
		for _, id := range t.PlayerIDs() {
			added = append(added, stats.TournamentResult{TournamentID: t.ID, PlayerID: id, Mode: t.Mode, Discipline: t.Discipline, Won: *v.State.WinnerID == id})
		}
		if err := s.store.AddTournamentResults(ctx, added); err != nil {
			return nil, err
		}
		tournamentResults = append(tournamentResults, added...)
	}
	for _, r := range tournamentResults {
		if !filter.CountsTournament(r) {
			continue
		}
		for i := range summaries {
			if summaries[i].Player.ID == r.PlayerID {
				summaries[i].AddTournamentResult(r)
			}
		}
	}
	return summaries, nil
}

// backfillTargetAttempts replays old completed games whose stored totals predate the
// breakdown. New results already carry it, including an empty breakdown for no darts.
func (s *Service) backfillTargetAttempts(ctx context.Context, results []stats.Result, filter stats.Filter) error {
	missing := make(map[int64]map[int64]int)
	for i, r := range results {
		if r.TargetAttempts != nil || !filter.CountsTargetAttempts(r) {
			continue
		}
		if missing[r.GameID] == nil {
			missing[r.GameID] = make(map[int64]int)
		}
		missing[r.GameID][r.PlayerID] = i
	}
	for gameID, byPlayer := range missing {
		g, err := s.store.GetGame(ctx, gameID)
		if err != nil {
			return err
		}
		darts, err := s.store.ListDarts(ctx, gameID)
		if err != nil {
			return err
		}
		state, err := g.PlayForStats(darts)
		if err != nil {
			return err
		}
		added := stats.ResultsOf(g, state)
		if err := s.store.FillTargetAttempts(ctx, added); err != nil {
			return err
		}
		for _, r := range added {
			if i, ok := byPlayer[r.PlayerID]; ok {
				results[i].TargetAttempts = r.TargetAttempts
			}
		}
	}
	return nil
}
