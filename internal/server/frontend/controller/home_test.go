package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

// A new game while the account's player waits in a lobby offers to leave it and create the
// new game with the same settings; the offer's form does both.
func TestCreateGameLeavesFirst(t *testing.T) {
	t.Parallel()
	s := newBotSite(t) // anna waits in a lobby
	form := url.Values{"mode": {"x01"}, "start_score": {"301"}, "out_mode": {"double"}, "legs": {"2"}}

	w := s.do("POST", "/games", form)
	body := w.Body.String()
	leave := `name="leave_game" value="` + strconv.FormatInt(s.gameID, 10) + `"`
	if w.Code != http.StatusBadRequest || !strings.Contains(body, leave) || !strings.Contains(body, `name="start_score" value="301"`) {
		t.Fatalf("creating while in the lobby: %d, want 400 with the offer to leave it and the form's values", w.Code)
	}

	form.Set("leave_game", strconv.FormatInt(s.gameID, 10))
	if w := s.do("POST", "/games", form); w.Code != http.StatusSeeOther {
		t.Fatalf("leave and create: %d %s, want a redirect to the new game", w.Code, w.Body)
	}
	if _, err := s.svc.Game(context.Background(), s.acc, s.gameID); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("the old lobby: %v, want it gone after anna left it", err)
	}
	games, err := s.svc.ListGames(context.Background(), s.acc, 1)
	if err != nil || len(games) != 1 || games[0].Game.Legs != 2 {
		t.Errorf("the new game: %+v, %v; want it with the form's settings", games, err)
	}
}

func TestSegmentTrainingFromForm(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/games?mode=segment_training&inner=on&single=on&any=on&double=on&hits=15", nil)
	g, err := gameFromForm(r)
	if err != nil {
		t.Fatal(err)
	}
	want := segmenttraining.Settings{Inner: true, Single: true, Any: true, Double: true, Hits: 15}
	if got, ok := g.Rules.(*segmenttraining.Settings); !ok || *got != want {
		t.Errorf("rules = %+v, want %+v", g.Rules, want)
	}
	r = httptest.NewRequest(http.MethodPost, "/games?mode=segment_training&outer=on&hits=abc", nil)
	if _, err := gameFromForm(r); !errors.Is(err, service.ErrInvalid) {
		t.Errorf("invalid hits: %v", err)
	}
}

func TestCustomTrainingFromForm(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/games?mode=segment_training&first=15&last=20&order=descending&personal=on&after_hits=3&bull=on&any=on&hits=10&multiplier_skips=on", nil)
	g, err := gameFromForm(r)
	if err != nil {
		t.Fatal(err)
	}
	want := segmenttraining.Settings{First: 15, Last: 20, Order: segmenttraining.Descending, Personal: true, AfterHits: 3, Bull: true, Any: true, Hits: 10, MultiplierSkips: true}
	if got := *g.Rules.(*segmenttraining.Settings); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestTrainingGameAndUndo(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	form := url.Values{"mode": {"segment_training"}, "first": {"19"}, "last": {"20"}, "order": {"ascending"}, "after_hits": {"1"}, "triple": {"on"}, "hits": {"all"}, "leave_game": {strconv.FormatInt(site.gameID, 10)}}
	w := site.do("POST", "/games", form)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("create training: %d", w.Code)
	}
	path := w.Header().Get("Location")
	if start := site.do("POST", path+"/start", nil); start.Code != http.StatusSeeOther {
		t.Fatalf("start training: %d", start.Code)
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(path, "/games/"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	check := func(w *httptest.ResponseRecorder, number uint8, hits int) {
		t.Helper()
		if w.Code != http.StatusOK {
			t.Fatalf("board status %d", w.Code)
		}
		v, err := site.svc.Game(t.Context(), site.acc, id)
		if err != nil {
			t.Fatal(err)
		}
		p := v.State.(segmenttraining.State).Players[0]
		if p.Target.Number != number || p.Hits != hits {
			t.Fatalf("got %+v, want target %d and %d hits", p, number, hits)
		}
	}
	check(site.do("POST", path+"/darts", url.Values{"number": {"19"}, "segment": {"triple"}}), 20, 1)
	check(site.do("POST", path+"/undo", nil), 19, 0)
}

func TestTrainingGoalPreview(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	for _, tc := range []struct {
		query   string
		count   string
		warning bool
	}{
		{"&inner=on&outer=on&single=on&double=on&triple=on&any=on&bull=on&round_limit=100", "121 targets", true},
		{"&any=on&round_limit=20", "20 targets", false},
		{"&any=on&round_limit=10&after_hits=1", "20 targets", false},
	} {
		w := site.do(http.MethodGet, "/training/goal?mode=segment_training&hits=all"+tc.query, nil)
		body := strings.ToLower(w.Body.String())
		if w.Code != http.StatusOK || !strings.Contains(body, tc.count) || strings.Contains(body, "will be decided") != tc.warning {
			t.Errorf("%s: status %d, body %s", tc.query, w.Code, body)
		}
	}
}
