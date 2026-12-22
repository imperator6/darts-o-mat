package camui

import (
	"bufio"
	"errors"
	"html"
	"image"
	_ "image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/cam/vision"
	"github.com/sj14/darts-o-mat/internal/common/dartboard"
)

func loadRGBA(t *testing.T, path string) *image.RGBA {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return vision.ToRGBA(img)
}

// newUI serves an app without cameras, with its configuration in a temporary directory.
func newUI(t *testing.T) (*camapp.App, *httptest.Server) {
	t.Helper()
	app, err := camapp.New(t.TempDir(), camapp.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	srv := httptest.NewServer(New(app).Routes())
	t.Cleanup(srv.Close)
	return app, srv
}

func get(t *testing.T, srv *httptest.Server, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestEventPages(t *testing.T) {
	t.Parallel()
	app, srv := newUI(t)
	frames := []*image.RGBA{
		loadRGBA(t, "../vision/testdata/cam1.jpg"),
		loadRGBA(t, "../vision/testdata/cam2.jpg"),
		loadRGBA(t, "../vision/testdata/cam3.jpg"),
	}
	names := []string{"cam1", "cam2", "cam3"}
	app.AddEvent(camapp.Event{BoardID: 1, Cameras: names, Game: 12, Event: &vision.Event{
		Kind:    vision.EventDart,
		Board:   dartboard.Point{X: 71, Y: 67},
		Dart:    dartboard.Hit{Number: 4, Segment: dartboard.Outer},
		Located: true,
		Cameras: map[int]vision.Tip{
			0: {Point: dartboard.Point{X: 74, Y: 66}, Radial: 1.8, Tangential: 1.3},
			1: {Point: dartboard.Point{X: 71, Y: 69}, Radial: 0.7, Tangential: 1.4},
			2: {Point: dartboard.Point{X: 69, Y: 67}, Radial: 1.9, Tangential: 1.1, Hidden: true},
		},
		Tips:   map[int]dartboard.Point{0: {X: 826, Y: 342}, 1: {X: 495, Y: 249}, 2: {X: 765, Y: 228}},
		Before: frames,
		After:  frames,
	}})
	app.AddEvent(camapp.Event{BoardID: 1, Cameras: names, ReportErr: errors.New("no game"), Event: &vision.Event{Kind: vision.EventTakeout, After: frames}})

	code, body := get(t, srv, "/")
	if code != 200 || !strings.Contains(body, ">4<") || !strings.Contains(body, "pulled out") {
		t.Errorf("overview: %d, events missing", code)
	}
	if !strings.Contains(body, "game 12") || !strings.Contains(body, "no game") {
		t.Errorf("overview: what the server did is missing")
	}
	if !strings.Contains(body, "waiting for a calibrated camera") {
		t.Errorf("overview: detection status missing")
	}
	code, body = get(t, srv, "/event/1")
	if code != 200 || !strings.Contains(body, "<svg") || !strings.Contains(body, "97.6") {
		t.Errorf("event page: %d, sketch or distance missing", code)
	}
	if !strings.Contains(body, "0.7 / 1.4") || !strings.Contains(body, "(hidden)") {
		t.Error("event page: resolution or hidden camera missing")
	}
	if code, body := get(t, srv, "/event/1/cam/0.jpg"); code != 200 || !strings.HasPrefix(body, "\xff\xd8") {
		t.Errorf("event image: %d, not a JPEG", code)
	}
	if !strings.Contains(body, `href="/event/1/cam/2/before.jpg"`) || !strings.Contains(body, `href="/event/1/cam/2/after.jpg"`) {
		t.Errorf("event page: links to the whole frames missing")
	}
	if !strings.Contains(body, `href="/event/1/trace"`) {
		t.Errorf("event page: link to the detection in detail missing")
	}
	// The detection in detail: these cameras aren't configured in the app, so each says
	// why it can't be computed again; a takeout has none.
	if code, body := get(t, srv, "/event/1/trace"); code != 200 || strings.Count(body, "no dart:") != 3 {
		t.Errorf("trace page: %d, want the three cameras' reasons", code)
	}
	if code, _ := get(t, srv, "/event/2/trace"); code != 404 {
		t.Errorf("trace of a takeout: %d, want 404", code)
	}

	// The whole frames download under the names darts-o-cam -save uses.
	resp, err := http.Get(srv.URL + "/event/1/cam/2/before.jpg")
	if err != nil {
		t.Fatal(err)
	}
	frame, _, err := image.Decode(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("whole frame: %v", err)
	}
	if got := resp.Header.Get("Content-Disposition"); got != `attachment; filename="001-cam3-before.jpg"` {
		t.Errorf("whole frame: Content-Disposition %q", got)
	}
	if frame.Bounds().Dx() != 1280 {
		t.Errorf("whole frame is %v, want the camera's 1280×720", frame.Bounds())
	}
	for _, path := range []string{"/event/1/cam/3/before.jpg", "/event/1/cam/0/during.jpg", "/event/99/cam/0/after.jpg"} {
		if code, _ := get(t, srv, path); code != 404 {
			t.Errorf("%s: %d, want 404", path, code)
		}
	}

	if code, _ := get(t, srv, "/event/99"); code != 404 {
		t.Errorf("unknown event: %d, want 404", code)
	}
	if code, _ := get(t, srv, "/cam/cam9/calibrate"); code != 404 {
		t.Errorf("unknown camera: %d, want 404", code)
	}
}

func TestSettings(t *testing.T) {
	t.Parallel()
	app, srv := newUI(t)
	post := func(values url.Values) (int, string) {
		t.Helper()
		// The detection's thresholds as the form shows them, unless given.
		for _, f := range detectionFields(textsEN{}, vision.DefaultWatchOptions) {
			if !values.Has(f.Name) {
				values.Set(f.Name, f.Value)
			}
		}
		if !values.Has("name") {
			values.Set("name", "Board")
		}
		resp, err := http.PostForm(srv.URL+"/board/1/settings", values)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}

	code, body := post(url.Values{"server": {"http://darts.local:3000/"}, "token": {" abc "}, "size": {"640x480"}, "fps": {"15"}})
	if code != 200 || !strings.Contains(body, "Saved") {
		t.Errorf("save: %d, not saved", code)
	}
	want := app.Boards()[0]
	want.Server, want.Token, want.Width, want.Height, want.FPS = "http://darts.local:3000", "abc", 640, 480, 15
	if got := app.Boards()[0]; got != want {
		t.Errorf("settings = %+v, want %+v", got, want)
	}
	if blur := want.Detection.Detect.Blur; blur != 1.42 {
		t.Errorf("blur = %v mm, want 1.42 as shown in the form", blur)
	}
	// Enter in a field submits with the form's first own submit button (buttons with a
	// form attribute belong to another form): that must save.
	_, page := get(t, srv, "/board/1/settings")
	before, after, found := strings.Cut(page, `action="/board/1/settings"`)
	start := strings.LastIndex(before, "<form ")
	form, _, closed := strings.Cut(after, "</form>")
	if !found || start < 0 || !closed || !strings.Contains(before[start:]+form, `method="post"`) {
		t.Fatal("missing settings POST form")
	}
	for _, button := range strings.Split(form, "<button")[1:] {
		tag := button[:strings.Index(button, ">")]
		if !strings.Contains(tag, `type="submit"`) || strings.Contains(tag, "form=") {
			continue
		}
		if !strings.HasPrefix(button[len(tag)+1:], "Save") {
			t.Errorf("the settings form's first submit button isn't Save: %s", button[:min(len(button), 300)])
		}
		break
	}

	if _, body := get(t, srv, "/"); !strings.Contains(body, "http://darts.local:3000") {
		t.Errorf("overview doesn't show the server")
	}

	// Each mistake is told in words of the page, in the user's language.
	for _, tt := range []struct {
		name   string
		values url.Values
		want   string
	}{
		{"server without scheme", url.Values{"server": {"darts.local"}, "size": {"640x480"}, "fps": {"15"}}, textsEN{}.ErrServerAddress()},
		{"weak threshold above the strong one", url.Values{"size": {"640x480"}, "fps": {"15"}, "weak_threshold": {"30"}}, textsEN{}.ErrWeakAboveStrong()},
		{"tip moved too far", url.Values{"size": {"640x480"}, "fps": {"15"}, "tip_shift": {"9"}}, textsEN{}.ErrTipShift("5")},
		{"no name", url.Values{"name": {" "}, "size": {"640x480"}, "fps": {"15"}}, textsEN{}.ErrNoBoardName()},
	} {
		if _, body := post(tt.values); !strings.Contains(body, html.EscapeString(tt.want)) {
			t.Errorf("%s: %q not shown", tt.name, tt.want)
		}
	}
	if got := app.Boards()[0]; got != want {
		t.Errorf("invalid settings were stored: %+v", got)
	}

	resp, err := http.PostForm(srv.URL+"/board/1/settings/defaults", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := app.Boards()[0].Detection; got != vision.DefaultWatchOptions {
		t.Errorf("after resetting: detection %+v, want the defaults", got)
	}
	want.Detection = vision.DefaultWatchOptions

	// The settings are kept for the next start.
	again, err := camapp.New(app.Dir(), camapp.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if got := again.Boards()[0]; got != want {
		t.Errorf("settings after a restart = %+v, want %+v", got, want)
	}
}

// The configuration directory doesn't exist before the first start: the cameras'
// images are saved into it when a camera is added, before any configuration is.
func TestNewCreatesDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir() + "/darts-o-cam"
	app, err := camapp.New(dir, camapp.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("config directory not created: %v", err)
	}
}

// The overview's list of detections updates itself: the stream sends the new list after
// every detection.
func TestEventStream(t *testing.T) {
	t.Parallel()
	app, srv := newUI(t)
	ctx := t.Context()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/board/1/events/stream", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}

	// The response has started: the stream is watching.
	frames := []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4))}
	app.AddEvent(camapp.Event{BoardID: 1, Cameras: []string{"cam1"}, Event: &vision.Event{
		Kind:    vision.EventDart,
		Dart:    dartboard.Hit{Number: 19, Segment: dartboard.Triple},
		Cameras: map[int]vision.Tip{0: {}},
		Before:  frames,
		After:   frames,
	}})

	sc := bufio.NewScanner(resp.Body)
	var event strings.Builder
	for sc.Scan() {
		line := sc.Text()
		if line == "" && event.Len() > 0 {
			break
		}
		event.WriteString(line + "\n")
	}
	if got := event.String(); !strings.HasPrefix(got, "event: events\n") || !strings.Contains(got, "T19") || !strings.Contains(got, `href="/event/1"`) {
		t.Errorf("stream sent %q, want the list with the new detection", got)
	}

	if _, body := get(t, srv, "/"); !strings.Contains(body, `sse-connect="/board/1/events/stream"`) || !strings.Contains(body, "/static/htmx-ext-sse.min.js") {
		t.Error("overview doesn't connect to the stream")
	}
}

// With one board the pages show no choice; a second one brings the tabs, and each board
// shows its own detections.
func TestBoards(t *testing.T) {
	t.Parallel()
	app, srv := newUI(t)
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := noRedirect.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/board/1" {
		t.Errorf("/ → %d %s, want a redirect to the first board", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, body := get(t, srv, "/board/1"); strings.Contains(body, "<nav class=\"mb-4") {
		t.Error("tabs shown with one board")
	}
	if code, _ := get(t, srv, "/board/2"); code != 404 {
		t.Errorf("unknown board: %d, want 404", code)
	}

	resp, err = noRedirect.PostForm(srv.URL+"/boards/add", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("Location") != "/board/2/settings" {
		t.Errorf("add board → %s", resp.Header.Get("Location"))
	}
	frames := []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4))}
	app.AddEvent(camapp.Event{BoardID: 2, Cameras: []string{"cam1"}, Event: &vision.Event{
		Kind: vision.EventDart, Dart: dartboard.Hit{Number: 19, Segment: dartboard.Triple},
		Cameras: map[int]vision.Tip{0: {}}, Before: frames, After: frames,
	}})
	_, one := get(t, srv, "/board/1")
	_, two := get(t, srv, "/board/2")
	if !strings.Contains(one, `href="/board/2"`) || !strings.Contains(two, `href="/board/1"`) {
		t.Error("no tabs with two boards")
	}
	if strings.Contains(one, "T19") || !strings.Contains(two, "T19") {
		t.Error("a detection isn't shown at its own board only")
	}

	// The last board stays.
	resp, err = http.PostForm(srv.URL+"/boards/2/remove", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = http.PostForm(srv.URL+"/boards/1/remove", nil)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "The last board can") || len(app.Boards()) != 1 {
		t.Errorf("removing the last board: %d boards left, page %q", len(app.Boards()), body)
	}
}
