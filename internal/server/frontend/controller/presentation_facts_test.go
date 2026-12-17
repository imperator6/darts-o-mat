package controller

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

var snapshotAttribute = regexp.MustCompile(`data-presentation="([^"]*)"`)

// fact is a presentation fact without what differs between games: ids and anchors.
type fact struct {
	Kind, Hit, Effect, Caller, Category string
	Score, Remaining                    uint64
}

// factsOf lists the facts of a snapshot in order, without the turn starts and takeouts:
// only the camera's board waits for the takeout.
func factsOf(s presentation.Snapshot) []fact {
	var facts []fact
	for _, e := range s.Entries {
		for _, f := range e.Facts {
			if f.Kind == "turn-started" || f.Kind == "takeout" {
				continue
			}
			facts = append(facts, fact{f.Kind, f.Hit, f.Effect, f.Caller, f.Category, f.Score, f.Remaining})
		}
	}
	return facts
}

func snapshotOf(t *testing.T, body string) presentation.Snapshot {
	t.Helper()
	matches := snapshotAttribute.FindAllStringSubmatch(body, -1)
	if len(matches) != 1 {
		t.Fatalf("%d snapshot attributes in the response", len(matches))
	}
	var s presentation.Snapshot
	if err := json.Unmarshal([]byte(html.UnescapeString(matches[0][1])), &s); err != nil {
		t.Fatalf("attribute is not JSON: %v", err)
	}
	return s
}

// A visit gives the same facts however its darts came in, typed through the page or sent by
// the camera. The page's response carries the snapshot of the stored game, and an account
// that doesn't see the game gets none of it.
func TestPresentationFactsDoNotDependOnTheWayIn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	camera := newBotSite(t)
	manual := *camera

	board, err := camera.svc.CreateBoard(ctx, camera.acc, "Keller")
	if err != nil {
		t.Fatal(err)
	}
	token, err := camera.svc.CreateBoardToken(ctx, camera.acc, board.ID)
	if err != nil {
		t.Fatal(err)
	}
	cameraBoard, err := camera.svc.AuthenticateBoard(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	g := game.Game{Settings: game.Settings{Mode: game.ModeX01, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}}
	// The account's own player sits in the site's lobby; guests play these games. Their
	// names are hostile on purpose.
	newGame := func(name string, boardID *int64) int64 {
		t.Helper()
		guest, err := camera.svc.CreateGuest(ctx, camera.acc, name)
		if err != nil {
			t.Fatal(err)
		}
		v, err := camera.svc.CreateGame(ctx, camera.acc, g, guest.ID, boardID)
		if err != nil {
			t.Fatal(err)
		}
		if err := camera.svc.Start(ctx, camera.acc, service.GameLobby(v.Game.ID)); err != nil {
			t.Fatal(err)
		}
		return v.Game.ID
	}
	camera.gameID = newGame(`Papa<script>alert(1)</script>`, &board.ID)
	manual.gameID = newGame(`Oma" onclick="x`, nil)

	var last string
	for range 3 {
		w := manual.do(http.MethodPost, "/games/"+strconv.FormatInt(manual.gameID, 10)+"/darts",
			url.Values{"number": {"20"}, "segment": {dartboard.Triple.String()}})
		if w.Code != http.StatusOK {
			t.Fatalf("manual dart: %d", w.Code)
		}
		last = w.Body.String()
		if _, err := camera.svc.AddBoardDart(ctx, cameraBoard, throw.Dart{Number: 20, Segment: dartboard.Triple}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := camera.svc.BoardTakeout(ctx, cameraBoard); err != nil {
		t.Fatal(err)
	}

	manualSnapshot := snapshotOf(t, last)
	page := camera.do(http.MethodGet, "/games/"+strconv.FormatInt(camera.gameID, 10)+"/board", nil)
	if page.Code != http.StatusOK {
		t.Fatalf("camera board: %d", page.Code)
	}
	cameraSnapshot := snapshotOf(t, page.Body.String())
	if got, want := factsOf(cameraSnapshot), factsOf(manualSnapshot); !reflect.DeepEqual(got, want) {
		t.Errorf("camera facts %+v, manual facts %+v", got, want)
	}
	wantKinds := []string{"dart-thrown", "dart-thrown", "dart-thrown", "visit-completed"}
	var kinds []string
	for _, f := range factsOf(manualSnapshot) {
		kinds = append(kinds, f.Kind)
	}
	if !reflect.DeepEqual(kinds, wantKinds) {
		t.Errorf("manual kinds %v, want %v", kinds, wantKinds)
	}

	stored, err := manual.svc.Game(ctx, manual.acc, manual.gameID)
	if err != nil {
		t.Fatal(err)
	}
	want, err := presentation.Derive(stored)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(manualSnapshot, want) {
		t.Error("the response's snapshot differs from the stored game's")
	}

	if _, err := manual.svc.Register(ctx, "ben", "", "", "password"); err != nil {
		t.Fatal(err)
	}
	token, _, err = manual.svc.Login(ctx, "ben", "password")
	if err != nil {
		t.Fatal(err)
	}
	stranger := manual
	stranger.cookie = &http.Cookie{Name: "darts_session", Value: token}
	for _, target := range []string{"/games/" + strconv.FormatInt(manual.gameID, 10) + "/board", "/games/" + strconv.FormatInt(manual.gameID, 10)} {
		w := stranger.do(http.MethodGet, target, nil)
		if w.Code == http.StatusOK || len(snapshotAttribute.FindString(w.Body.String())) > 0 {
			t.Errorf("%s for a stranger: %d", target, w.Code)
		}
	}
}
