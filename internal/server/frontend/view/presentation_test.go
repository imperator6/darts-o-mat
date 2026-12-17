package view

import (
	"bytes"
	"context"
	stdhtml "html"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation/callerimport"
)

func TestPresentationSettings(t *testing.T) {
	t.Parallel()
	for _, lang := range []i18n.Lang{i18n.English, i18n.German} {
		t.Run(string(lang), func(t *testing.T) {
			t.Parallel()
			catalogue, err := presentation.NewCatalogue(nil)
			if err != nil {
				t.Fatal(err)
			}
			texts := textsOf(lang)
			render := func() string {
				t.Helper()
				var output bytes.Buffer
				if err := PresentationSettings("anna", catalogue, callerimport.Starters()).Render(i18n.With(context.Background(), lang), &output); err != nil {
					t.Fatal(err)
				}
				return output.String()
			}
			html := render()
			for _, want := range []string{
				`href="/settings"`, `href="/effects" aria-current="page"`, ">" + texts.SettingsAccount() + "<",
				texts.PresentationNoCaller(), texts.PresentationNoJavaScript(),
				`name="effects.enabled" type="checkbox" checked`,
				`name="animations.enabled" type="checkbox" checked`,
				`name="caller.volume" type="range" min="0" max="100" step="1" value="50"`,
				`name="caller.categories.darts"`, `name="caller.categories.wins"`,
				`data-preview="caller" disabled`, `/presentation/modules/settings.js`,
				texts.CallerInstallTitle(), texts.CallerInstallIntro(), texts.CallerInstallSetup(), texts.CallerInstallFlag(), texts.CallerInstallEnv(), texts.CallerInstallDocker(),
				callerFlagExample, callerEnvExample, callerDockerExample,
				texts.CallerInstallDownload(), texts.CallerInstallCopy(), texts.CallerInstallRestart(),
				texts.CallerInstallTerms(), texts.CallerInstallProject(), texts.CallerInstallCatalogue(),
				texts.CallerInstallSupported(), callerimport.ProjectURL, callerimport.CatalogueURL,
			} {
				if !strings.Contains(html, stdhtml.EscapeString(want)) && !strings.Contains(html, want) {
					t.Errorf("no-media page missing %q", want)
				}
			}
			for _, starter := range callerimport.Starters() {
				if !strings.Contains(html, `href="`+starter.URL+`"`) ||
					!strings.Contains(html, starter.Name+" — "+texts.PresentationLanguage(starter.Language)) {
					t.Errorf("no-media help missing starter %s", starter.ID)
				}
			}
			// The catalogue is already validated at startup; labels must use the
			// voice's language rather than the interface's current language.
			catalogue.Callers = []presentation.Bundle{
				{ID: "joey", Name: "Joey", Language: "en"},
				{ID: "daniel", Name: "Daniel", Language: "de"},
				{ID: "vicki", Name: "Vicki", Language: "de"},
			}
			html = render()
			for _, want := range []string{
				"Joey — " + texts.PresentationLanguage("en"),
				"Daniel — " + texts.PresentationLanguage("de"),
				"Vicki — " + texts.PresentationLanguage("de"),
			} {
				if !strings.Contains(html, want) {
					t.Errorf("installed voices missing %q", want)
				}
			}
			if strings.Contains(html, texts.PresentationNoCaller()) {
				t.Error("installed voices reported unavailable")
			}
			if !strings.Contains(html, `id="caller-install-help"`) {
				t.Error("installed voices hide installation help")
			}
		})
	}
}
