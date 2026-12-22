package controller

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestGameHistory(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	path := "/games/" + strconv.FormatInt(site.gameID, 10)
	if w := site.do("POST", path+"/start", nil); w.Code != http.StatusSeeOther {
		t.Fatalf("start: %d", w.Code)
	}
	if w := site.do("POST", path+"/darts", url.Values{"number": {"7"}, "segment": {"miss"}}); w.Code != http.StatusOK {
		t.Fatalf("throw: %d", w.Code)
	}
	for _, query := range []string{"", "?end=1"} {
		w := site.do("GET", path+"/history"+query, nil)
		html := w.Body.String()
		if w.Code != http.StatusOK || !strings.Contains(html, `hx-get="`+path+`/darts/`) || strings.Contains(html, `id="board"`) {
			t.Fatalf("expected just the editable history, got %d: %s", w.Code, html)
		}
	}
	for _, cursor := range []string{"-1", "0", "abc", "99999999999999999999"} {
		if w := site.do("GET", path+"/history?end="+cursor, nil); w.Code != http.StatusBadRequest {
			t.Errorf("end=%s: got %d", cursor, w.Code)
		}
	}
}

func TestDartFromForm(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		form url.Values
		want throw.Dart
		ok   bool
	}{
		{"inner single", url.Values{"number": {"20"}, "segment": {"inner"}}, throw.Dart{Number: 20, Segment: dartboard.Inner}, true},
		{"outer single", url.Values{"number": {"20"}, "segment": {"outer"}}, throw.Dart{Number: 20, Segment: dartboard.Outer}, true},
		{"keypad single", url.Values{"number": {"20"}, "segment": {"single"}}, throw.Dart{Number: 20, Segment: dartboard.Single}, true},
		{"double", url.Values{"number": {"20"}, "segment": {"double"}}, throw.Dart{Number: 20, Segment: dartboard.Double}, true},
		{"triple", url.Values{"number": {"20"}, "segment": {"triple"}}, throw.Dart{Number: 20, Segment: dartboard.Triple}, true},
		{"bull", url.Values{"number": {"25"}, "segment": {"bull"}}, throw.Dart{Number: 25, Segment: dartboard.Bull}, true},
		{"bullseye", url.Values{"number": {"25"}, "segment": {"bullseye"}}, throw.Dart{Number: 25, Segment: dartboard.Bullseye}, true},
		{"keypad single bull", url.Values{"number": {"25"}, "segment": {"single"}}, throw.Dart{Number: 25, Segment: dartboard.Bull}, true},
		{"keypad double bull", url.Values{"number": {"25"}, "segment": {"double"}}, throw.Dart{Number: 25, Segment: dartboard.Bullseye}, true},
		{"miss", url.Values{"miss": {"true"}}, throw.Dart{Segment: dartboard.Miss}, true},
		{"miss beside a number (board)", url.Values{"number": {"7"}, "segment": {"miss"}}, throw.Dart{Number: 7, Segment: dartboard.Miss}, true},
		{"wrong case", url.Values{"number": {"20"}, "segment": {"Inner"}}, throw.Dart{}, false},
		{"unknown segment", url.Values{"number": {"20"}, "segment": {"middle"}}, throw.Dart{}, false},
		{"no segment is left to validation", url.Values{"number": {"20"}}, throw.Dart{Number: 20, Segment: dartboard.NoSegment}, true},
		{"no number", url.Values{"segment": {"inner"}}, throw.Dart{}, false},
		{"number too big", url.Values{"number": {"300"}, "segment": {"inner"}}, throw.Dart{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(http.MethodPost, "/games/1/darts", strings.NewReader(tt.form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			got, ok := dartFromForm(r)
			if ok != tt.ok || got != tt.want {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

// Choosing the keypad or the board stores it in a cookie for this device and loads the
// game page again; anything but the keypad is the board.
func TestChooseInput(t *testing.T) {
	t.Parallel()
	router := chi.NewRouter()
	router.Post("/games/{id}/input", (&Controller{}).chooseInput)
	for input, want := range map[string]string{"keypad": "keypad", "board": "board", "": "board"} {
		form := url.Values{"input": {input}}
		r := httptest.NewRequest(http.MethodPost, "/games/7/input", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/games/7" {
			t.Errorf("input %q: status %d to %q, want 303 to the game", input, w.Code, w.Header().Get("Location"))
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != inputCookie || cookies[0].Value != want {
			t.Errorf("input %q: cookies %v, want %s=%s", input, cookies, inputCookie, want)
		}
	}
}
