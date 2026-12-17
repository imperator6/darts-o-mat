package controller

import (
	"context"
	"encoding/json"
	stdhtml "html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation/callerimport"
)

func TestPresentationRoutes(t *testing.T) {
	t.Parallel()
	site := newBotSite(t)
	w := site.do("GET", "/presentation/catalogue", nil)
	var catalogue presentation.Catalogue
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &catalogue) != nil ||
		len(catalogue.Callers) != 0 || len(catalogue.Effects) != 2 {
		t.Fatalf("no-media catalogue: %d %s", w.Code, w.Body)
	}
	for _, target := range []string{"/effects", "/presentation/catalogue", "/presentation/callers/joey/sample"} {
		request := httptest.NewRequest("GET", target, nil)
		response := httptest.NewRecorder()
		site.h.ServeHTTP(response, request)
		if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
			t.Fatalf("unauthenticated %s: %d %v", target, response.Code, response.Header())
		}
	}
	if w := site.do("GET", "/presentation/callers/joey/sample", nil); w.Code != http.StatusNotFound {
		t.Fatalf("absent caller status %d", w.Code)
	}
	if w := site.do("GET", "/presentation/modules/catalogue.js", nil); w.Code != http.StatusOK {
		t.Fatalf("module status %d", w.Code)
	}
	if w := site.do("GET", "/effects", nil); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "No caller recordings are installed") ||
		!strings.Contains(w.Body.String(), `href="/settings"`) {
		t.Fatalf("no-media settings: %d %s", w.Code, w.Body)
	}
	if w := site.do("GET", "/settings/presentation", nil); w.Code != http.StatusNotFound {
		t.Fatalf("old path status %d", w.Code)
	}
}

func TestCallerHelpForNonAdmin(t *testing.T) {
	t.Parallel()
	for _, language := range []string{"en", "de"} {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			site := newBotSite(t)
			ctx := context.Background()
			acc, err := site.svc.Register(ctx, "ben", "", "", "password")
			if err != nil {
				t.Fatal(err)
			}
			if acc.Admin {
				t.Fatal("fixture must not be an administrator")
			}
			if _, err := site.svc.SetLanguage(ctx, acc, language); err != nil {
				t.Fatal(err)
			}
			token, _, err := site.svc.Login(ctx, "ben", "password")
			if err != nil {
				t.Fatal(err)
			}
			site.cookie.Value = token
			directory := t.TempDir()
			library, err := presentation.OpenLibrary(directory)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { library.Close() })
			site.h = New(site.svc).WithCallers(library).Routes()

			response := site.do("GET", "/effects", nil)
			body := stdhtml.UnescapeString(response.Body.String())
			if response.Code != http.StatusOK || !strings.Contains(body, `id="caller-install-help"`) {
				t.Fatalf("non-admin help: %d %s", response.Code, body)
			}
			for _, profile := range callerimport.Starters() {
				if !strings.Contains(body, `href="`+profile.URL+`"`) {
					t.Errorf("missing supported download %s", profile.ID)
				}
			}
			for _, secret := range []string{directory, strings.ReplaceAll(directory, `\`, "/")} {
				if strings.Contains(body, secret) {
					t.Error("resolved caller directory disclosed")
				}
			}
			if strings.Contains(body, `type="file"`) || strings.Contains(body, `multipart/form-data`) {
				t.Error("help must not offer browser uploads")
			}
			help := regexp.MustCompile(`(?s)<details id="caller-install-help".*?</details>`).FindString(body)
			if !strings.Contains(help, "<ol ") || !strings.Contains(help, "<summary ") ||
				strings.Contains(help, "<button") || strings.Contains(help, "<form") || strings.Contains(help, "hx-") {
				t.Error("help must be ordered, read-only and available without JavaScript")
			}
			// External sites may be linked, but never loaded as page resources.
			for _, tag := range regexp.MustCompile(`(?i)<(?:script|img|link|iframe|audio|video|source)\b[^>]*>`).FindAllString(body, -1) {
				if regexp.MustCompile(`(?i)(?:src|href)\s*=\s*["'](?:https?:)?//`).MatchString(tag) {
					t.Errorf("automatic third-party resource: %s", tag)
				}
			}
			for _, path := range []string{"/effects", "/effects/upload", "/effects/install", "/presentation/upload", "/presentation/install"} {
				status := site.do("POST", path, nil).Code
				if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
					t.Errorf("unexpected mutation endpoint %s: %d", path, status)
				}
			}
		})
	}
}
