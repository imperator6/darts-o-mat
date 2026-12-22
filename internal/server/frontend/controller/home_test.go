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

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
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

func TestTrainingClockPreset(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		language, path, goal string
	}{
		{"en", "/?mode=segment_training&preset=around-the-clock", "Reach the end of the sequence"},
		{"de", "/?mode=segment_training&preset=around-the-clock", "Ende der Reihenfolge erreichen"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			t.Parallel()
			site := newBotSite(t)
			ctx := t.Context()
			if _, err := site.svc.SetLanguage(ctx, site.acc, tc.language); err != nil {
				t.Fatal(err)
			}
			preset := site.do(http.MethodGet, tc.path, nil)
			for _, input := range []string{
				tc.goal,
				`name="any" value="on" checked`,
				`name="bull" value="on" checked`,
				`name="order" value="ascending" checked`,
				`name="personal" value="on" checked`,
				`name="after_hits" value="1" required min="0" max="100"`,
				`name="hits" value="sequence" checked`,
			} {
				if preset.Code != http.StatusOK || !strings.Contains(preset.Body.String(), input) {
					t.Errorf("preset: %d, missing %s", preset.Code, input)
				}
			}
			form := url.Values{
				"mode": {"segment_training"}, "order": {"ascending"}, "after_hits": {"1"},
				"personal": {"on"}, "hits": {"sequence"}, "any": {"on"}, "bull": {"on"}, "multiplier_skips": {"on"},
				"leave_game": {strconv.FormatInt(site.gameID, 10)},
			}
			created := site.do(http.MethodPost, "/games", form)
			if created.Code != http.StatusSeeOther {
				t.Fatalf("create training: %d", created.Code)
			}
			games, err := site.svc.ListGames(ctx, site.acc, 1)
			if err != nil || len(games) != 1 || games[0].Game.Discipline != game.TrainingClock {
				t.Fatalf("created games: %+v, %v; want one in the Around the Clock discipline", games, err)
			}
			want := segmenttraining.ClockSettings()
			want.MultiplierSkips = true
			if got := *games[0].Game.Rules.(*segmenttraining.Settings); got != want {
				t.Errorf("rules = %+v, want %+v", got, want)
			}
		})
	}
}

func TestShanghaiPreset(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	preset := site.do(http.MethodGet, "/?mode=segment_training&preset=shanghai", nil)
	if preset.Code != http.StatusOK || !strings.Contains(preset.Body.String(), `name="hits" value="shanghai"`) {
		t.Fatalf("Shanghai preset: status %d, no Shanghai goal", preset.Code)
	}
	form := url.Values{
		"mode": {"segment_training"}, "hits": {"shanghai"}, "first": {"7"}, "last": {"7"},
		"leave_game": {strconv.FormatInt(site.gameID, 10)},
	}
	created := site.do(http.MethodPost, "/games", form)
	if created.Code != http.StatusSeeOther {
		t.Fatalf("create Shanghai: %d", created.Code)
	}
	path := created.Header().Get("Location")
	if start := site.do(http.MethodPost, path+"/start", nil); start.Code != http.StatusSeeOther {
		t.Fatalf("start Shanghai: %d", start.Code)
	}
	keypad := site.do(http.MethodGet, path+"/keypad", nil)
	for _, label := range []string{"S7", "D7", "T7"} {
		if !strings.Contains(keypad.Body.String(), ">"+label+"<") {
			t.Errorf("Shanghai keypad: missing %s", label)
		}
	}
	for _, field := range []string{"triple", "double", "single"} {
		w := site.do(http.MethodPost, path+"/darts", url.Values{"number": {"7"}, "segment": {field}})
		if w.Code != http.StatusOK {
			t.Fatalf("Shanghai dart %s: %d", field, w.Code)
		}
	}
	page := site.do(http.MethodGet, path, nil)
	if !strings.Contains(page.Body.String(), "Shanghai!") || !strings.Contains(page.Body.String(), ">42<") {
		t.Error("finished Shanghai should show the combination and its 42 points")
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
		if w.Code != http.StatusOK || !strings.Contains(body, tc.count) || strings.Contains(body, "will be decided") != tc.warning ||
			!strings.Contains(body, "skips only apply") {
			t.Errorf("%s: status %d, body %s", tc.query, w.Code, body)
		}
	}
}

func TestTrainingRulesAcrossPages(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		language, random, ascending, eachRound, afterStep, skipHint string
	}{
		{"en", "Random", "Ascending", "Each round", "After 1 step", "scores one hit"},
		{"de", "Zufällig", "Aufsteigend", "Jede Runde", "Nach 1 Schritt", "einen Treffer"},
	} {
		t.Run(tc.language, func(t *testing.T) {
			t.Parallel()
			site := newBotSite(t)
			ctx := t.Context()
			if _, err := site.svc.SetLanguage(ctx, site.acc, tc.language); err != nil {
				t.Fatal(err)
			}
			check := func(w *httptest.ResponseRecorder, status int, texts ...string) {
				t.Helper()
				if w.Code != status {
					t.Fatalf("status = %d, want %d", w.Code, status)
				}
				for _, text := range texts {
					if !strings.Contains(w.Body.String(), text) {
						t.Errorf("missing %q", text)
					}
				}
			}

			home := "/?mode=segment_training"
			check(site.do("GET", home, nil), http.StatusOK, tc.random, `name="after_hits" value="0" required min="0" max="100"`)
			check(site.do("GET", "/lobbies?mode=segment_training&order=random&after_hits=round", nil), http.StatusOK,
				`value="random" selected>`+tc.random, `value="round" selected>`+tc.eachRound)
			check(site.do("GET", "/lobbies?mode=segment_training&order=ascending&after_hits=1", nil), http.StatusOK,
				`value="ascending" selected>`+tc.ascending, `value="1" selected>`+tc.afterStep)
			check(site.do("GET", "/training/goal?mode=segment_training&hits=5&any=on&after_hits=1", nil), http.StatusOK, tc.skipHint)

			form := url.Values{
				"mode": {"segment_training"}, "order": {"ascending"}, "after_hits": {"1"},
				"any": {"on"}, "hits": {"5"}, "multiplier_skips": {"on"}, "leave_game": {strconv.FormatInt(site.gameID, 10)},
			}
			created := site.do("POST", "/games", form)
			check(created, http.StatusSeeOther)
			path := created.Header().Get("Location")
			id, err := strconv.ParseInt(strings.TrimPrefix(path, "/games/"), 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			guest, err := site.svc.CreateGuest(ctx, site.acc, "Ben")
			if err != nil {
				t.Fatal(err)
			}
			if err := site.svc.AddPlayer(ctx, site.acc, service.GameLobby(id), guest.ID); err != nil {
				t.Fatal(err)
			}
			check(site.do("GET", path, nil), http.StatusOK, tc.ascending, tc.afterStep)
			check(site.do("GET", home, nil), http.StatusOK, `name="order" value="ascending" checked`,
				`name="after_hits" value="1" required min="0" max="100"`, `id="training-skips"`, `name="multiplier_skips" value="on" checked`)
			check(site.do("POST", path+"/start", nil), http.StatusSeeOther)
			check(site.do("GET", path+"/keypad", nil), http.StatusOK, tc.skipHint, "T1")

			dart := func(number, segment string) {
				t.Helper()
				check(site.do("POST", path+"/darts", url.Values{"number": {number}, "segment": {segment}}), http.StatusOK)
			}
			dart("1", "triple")
			v, err := site.svc.Game(ctx, site.acc, id)
			if err != nil {
				t.Fatal(err)
			}
			players := v.State.(segmenttraining.State).Players
			if players[0].Target.Number != 4 || players[1].Target.Number != 4 || players[0].Hits != 1 || players[1].Hits != 0 {
				t.Fatalf("expected a shared advance to 4 and one hit for the thrower: %+v", players)
			}

			dart("4", "single")
			dart("5", "single")
			for range 3 {
				dart("0", "miss")
			}
			dart("6", "single")
			dart("7", "single")
			rematch := site.do("POST", path+"/rematch", nil)
			check(rematch, http.StatusSeeOther)
			newPath := rematch.Header().Get("Location")
			if newPath == path {
				t.Fatal("rematch returned the original game")
			}
			check(site.do("GET", newPath+"/keypad", nil), http.StatusOK, tc.skipHint, "T1")
			settings, err := site.svc.NewSettings(ctx, site.acc, game.ModeSegmentTraining)
			if err != nil {
				t.Fatal(err)
			}
			if *settings.Rules.(*segmenttraining.Settings) != *v.Game.Rules.(*segmenttraining.Settings) {
				t.Fatalf("restored settings = %+v; want %+v", settings.Rules, v.Game.Rules)
			}
		})
	}
}
