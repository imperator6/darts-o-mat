package store

import (
	"context"
	"maps"
	"os"
	"slices"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
)

func TestStatsStorage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	testListRecentResults(t, st)
	testTargetAttemptsStorage(t, st)
	testStatsDefaults(t, st)

	if os.Getenv(storetest.PostgresEnv) != "" {
		pg := newPostgresDatabase(t, "darts_o_mat_recent_results")
		testListRecentResults(t, pg)
		testTargetAttemptsStorage(t, pg)
		testStatsDefaults(t, pg)
	}
}

func testStatsDefaults(t *testing.T, st *Store) {
	t.Helper()
	const player = 99
	checkStatsBatch(t, st.AddResults, st.ListResults, player,
		stats.Result{PlayerID: player, GameID: 1},
		stats.Result{PlayerID: player, GameID: 2, Discipline: "other", Bots: true},
		stats.Result{PlayerID: player, GameID: 1, Discipline: "other", Bots: true})
	checkStatsBatch(t, st.AddTournamentResults, st.ListTournamentResults, player,
		stats.TournamentResult{PlayerID: player, TournamentID: 1},
		stats.TournamentResult{PlayerID: player, TournamentID: 2, Discipline: "other"},
		stats.TournamentResult{PlayerID: player, TournamentID: 1, Discipline: "other"})
	checkStatsBatch(t, st.AddQuits, st.ListQuits, player,
		stats.Quit{PlayerID: player, TargetID: 1},
		stats.Quit{PlayerID: player, TargetID: 2, Discipline: "other"},
		stats.Quit{PlayerID: player, TargetID: 1, Discipline: "other"})
}

func checkStatsBatch[T comparable](t *testing.T, add func(context.Context, []T) error,
	list func(context.Context, []int64) ([]T, error), player int64, standard, explicit, duplicate T) {
	t.Helper()
	for _, batch := range [][]T{{standard, explicit, duplicate}, {duplicate, standard}} {
		if err := add(t.Context(), batch); err != nil {
			t.Fatal(err)
		}
	}
	got, err := list(t.Context(), []int64{player})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !slices.Contains(got, standard) || !slices.Contains(got, explicit) {
		t.Errorf("got %+v, want %+v and %+v", got, standard, explicit)
	}
}

func testTargetAttemptsStorage(t *testing.T, st *Store) {
	t.Helper()
	ctx := t.Context()
	want := targets.KindCounts{"double": {Hits: 1, Attempts: 2}}
	empty := targets.KindCounts{}
	legacy := stats.Result{GameID: 31, PlayerID: 31, Mode: game.ModeSegmentTraining, Hits: 1}
	modern := stats.Result{GameID: 32, PlayerID: 31, Mode: game.ModeSegmentTraining, TargetAttempts: &empty}
	if err := st.AddResults(ctx, []stats.Result{legacy, modern}); err != nil {
		t.Fatal(err)
	}
	legacy.TargetAttempts = &want
	legacy.Hits = 0 // backfill must only fill the new column
	modern.TargetAttempts = &want
	if err := st.FillTargetAttempts(ctx, []stats.Result{legacy, modern}); err != nil {
		t.Fatal(err)
	}
	got, err := st.ListResults(ctx, []int64{31})
	if err != nil || len(got) != 2 {
		t.Fatalf("results = %+v, %v", got, err)
	}
	if got[0].TargetAttempts == nil || !maps.Equal(*got[0].TargetAttempts, want) || got[0].Hits != 1 {
		t.Errorf("backfilled result = %+v", got[0])
	}
	if got[1].TargetAttempts == nil || len(*got[1].TargetAttempts) != 0 {
		t.Errorf("already filled empty breakdown was changed: %+v", got[1])
	}
}

func testListRecentResults(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	var results []stats.Result
	for id := int64(1); id <= 25; id++ { // player 1: 25 games of X01
		results = append(results, stats.Result{GameID: id, PlayerID: 1, Mode: game.ModeX01})
	}
	results = append(results,
		stats.Result{GameID: 26, PlayerID: 1, Mode: game.ModeSegmentTraining},
		stats.Result{GameID: 1, PlayerID: 2, Mode: game.ModeX01},
		stats.Result{GameID: 2, PlayerID: 2, Mode: game.ModeX01},
		stats.Result{GameID: 3, PlayerID: 3, Mode: game.ModeX01}, // not asked for
	)
	// A mixed batch must preserve the discipline even when the first row uses the default.
	results = append(results, stats.Result{GameID: 4, PlayerID: 2, Mode: game.ModeX01, Discipline: "other"})
	if err := st.AddResults(ctx, results); err != nil {
		t.Fatal(err)
	}

	got, err := st.ListRecentResults(ctx, []int64{1, 2}, game.ModeX01, game.StandardDiscipline, 20)
	if err != nil {
		t.Fatal(err)
	}
	games := map[int64][]int64{}
	for _, r := range got {
		if r.Mode != game.ModeX01 || r.Discipline != game.StandardDiscipline {
			t.Errorf("a result of %s, discipline %q", r.Mode, r.Discipline)
		}
		games[r.PlayerID] = append(games[r.PlayerID], r.GameID)
	}
	for _, ids := range games {
		slices.Sort(ids)
	}
	if want := []int64{6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25}; !slices.Equal(games[1], want) {
		t.Errorf("player 1: games %v, want the 20 most recent", games[1])
	}
	if !slices.Equal(games[2], []int64{1, 2}) || len(games) != 2 {
		t.Errorf("games = %v, want player 2's two and nobody else's", games)
	}
}
