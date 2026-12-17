package assets

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModules(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"catalogue.js", "assets.go", "../assets.go", "source.zip", "unknown.js"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			ServeModule(w, httptest.NewRequest("GET", "/presentation/modules/"+name, nil))
			want := http.StatusNotFound
			if name == "catalogue.js" {
				want = http.StatusOK
				if w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
					t.Fatal("module MIME type missing")
				}
			}
			if w.Code != want {
				t.Fatalf("status %d, want %d", w.Code, want)
			}
		})
	}
}
