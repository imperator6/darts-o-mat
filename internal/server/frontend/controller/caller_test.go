package controller

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/caller"
)

func TestCallerClip(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	dir := t.TempDir()
	p := filepath.Join(dir, "joey")
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"caller.json": `{"id":"joey","name":"Joey","language":"en","source":{},"cues":{"bust":["a-b_1.mp3","end.wav"]}}`,
		"a-b_1.mp3":   "first", "end.wav": "last", "unused.mp3": "private",
	} {
		if err := os.WriteFile(filepath.Join(p, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	lib := caller.Discover(dir)
	t.Cleanup(lib.Close)
	site.h = New(site.svc, lib).Routes()
	const path = "/callers/joey/a-b_1.mp3"
	w := httptest.NewRecorder()
	site.h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("anonymous: %d", w.Code)
	}
	for _, tc := range []struct{ path, mime, body string }{
		{"/callers/joey", "application/json", "{\"bust\":[\"a-b_1.mp3\",\"end.wav\"]}\n"},
		{path, "audio/mpeg", "first"}, {"/callers/joey/end.wav", "audio/wav", "last"},
	} {
		w := site.do("GET", tc.path, nil)
		if w.Code != 200 || w.Header().Get("Content-Type") != tc.mime || w.Body.String() != tc.body {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
	for _, target := range []string{"unknown/end.wav", "joey/unused.mp3", "joey/caller.json", "joey/../end.wav", "joey/..%2fend.wav", "joey/..%5cend.wav", "joey/END.WAV", "joey/"} {
		if w := site.do("GET", "/callers/"+target, nil); w.Code != 404 {
			t.Errorf("%s: %d", target, w.Code)
		}
	}
}
