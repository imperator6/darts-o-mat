package view

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

var presentationAttribute = regexp.MustCompile(`data-presentation="([^"]*)"`)

// TestBoardRendersOneSnapshotInEveryVariant checks that the lobby and every variant of the
// scores carry the same single snapshot, as an escaped attribute even for hostile names.
func TestBoardRendersOneSnapshotInEveryVariant(t *testing.T) {
	t.Parallel()
	hostile := `Anna" onmouseover="x"><script>alert(1)</script>&`
	g := game.Game{ID: 7, Settings: game.Settings{
		Mode: game.ModeX01, Legs: 1, Sets: 1,
		Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble},
	}, Participants: []game.Participant{{PlayerID: 1}, {PlayerID: 2}}}
	players := []player.Player{{ID: 1, Name: hostile}, {ID: 2, Name: "<b>Bob</b>"}}
	darts := []throw.Dart{
		{ID: 1, PlayerID: 1, Number: 20, Segment: dartboard.Triple},
		{ID: 2, PlayerID: 1, Number: 20, Segment: dartboard.Triple},
		{ID: 3, PlayerID: 1, Number: 20, Segment: dartboard.Triple},
	}
	state, err := g.Play(darts)
	if err != nil {
		t.Fatal(err)
	}
	started := service.GameView{Game: g, Players: players, Darts: darts, State: state, Started: true, CanThrow: true}
	lobby := service.GameView{Game: g, Players: players}

	pages := map[string]struct {
		view   service.GameView
		render func(*bytes.Buffer) error
	}{
		"lobby": {lobby, func(b *bytes.Buffer) error { return Board(lobby, "").Render(context.Background(), b) }},
		"board": {started, func(b *bytes.Buffer) error { return Board(started, "").Render(context.Background(), b) }},
		"editing": {started, func(b *bytes.Buffer) error {
			return BoardEditing(started, "", darts[2]).Render(context.Background(), b)
		}},
		"adding": {started, func(b *bytes.Buffer) error { return BoardAdding(started, "").Render(context.Background(), b) }},
	}
	for name, p := range pages {
		var b bytes.Buffer
		if err := p.render(&b); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		page := b.String()
		matches := presentationAttribute.FindAllStringSubmatch(page, -1)
		if len(matches) != 1 {
			t.Fatalf("%s: %d snapshot attributes", name, len(matches))
		}
		if strings.Contains(page, "<script>alert") {
			t.Errorf("%s: a name reached the page unescaped", name)
		}
		want, err := presentation.Derive(p.view)
		if err != nil {
			t.Fatal(err)
		}
		var got presentation.Snapshot
		if err := json.Unmarshal([]byte(html.UnescapeString(matches[0][1])), &got); err != nil {
			t.Fatalf("%s: attribute is not JSON: %v", name, err)
		}
		wantJSON, _ := json.Marshal(want)
		gotJSON, _ := json.Marshal(got)
		if string(wantJSON) != string(gotJSON) {
			t.Errorf("%s: snapshot differs from Derive:\n%s\n%s", name, gotJSON, wantJSON)
		}
	}
}
