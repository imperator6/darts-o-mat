package presentation

import (
	"encoding/json"
	"strings"
	"testing"
)

func testManifest() Manifest {
	manifest := Manifest{
		Version: ManifestVersion, ID: "joey", Name: "Joey", Language: "en",
		Source: Source{
			URL: "https://example.org/voice.zip", SHA256: strings.Repeat("a", 64),
			Attribution: "Source voice", Conversion: "fixture-v1",
		},
		Tokens:  map[string]string{"sample": "audio/sample.mp3"},
		Cues:    make(map[string][]string),
		Preview: []string{"total.180", "bust", "win.leg", "checkout.170"},
	}
	for _, cue := range CallerCues() {
		manifest.Cues[cue] = []string{"sample"}
	}
	return manifest
}

func TestManifestRoundTrip(t *testing.T) {
	t.Parallel()
	manifest := testManifest()
	manifest.Tokens["require"] = "audio/require.WAV"
	manifest.Cues["checkout.170"] = []string{"require", "sample"}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeManifest(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != manifest.ID || got.Language != "en" || len(got.Cues["checkout.170"]) != 2 {
		t.Fatalf("unexpected manifest: %+v", got)
	}
}

func TestManifestInvalidPaths(t *testing.T) {
	t.Parallel()
	for _, filename := range []string{
		"../clip.mp3", "/clip.mp3", "audio/../../clip.mp3", `audio\clip.mp3`,
		"C:/clip.mp3", "https://example.org/clip.mp3", "clip.mp3?key=secret",
		"clip.mp3#fragment", "clip.mp3:secret", "audio//clip.mp3", "./clip.mp3",
		"clip.ogg", "source.zip", "clip.js", "NUL.mp3", "audio/CON/clip.mp3",
		"audio./clip.mp3", "audio/clip .mp3", "audio/%2e%2e/clip.mp3",
	} {
		t.Run(filename, func(t *testing.T) {
			t.Parallel()
			manifest := testManifest()
			manifest.Tokens["sample"] = filename
			if err := manifest.Validate(); err == nil {
				t.Fatalf("accepted unsafe or unsupported filename %q", filename)
			}
		})
	}
}

func TestManifestMissingCuesStaySilent(t *testing.T) {
	t.Parallel()
	manifest := testManifest()
	delete(manifest.Cues, "win.set")
	if err := manifest.Validate(); err != nil {
		t.Fatalf("a pack without a recording for a cue must stay valid: %v", err)
	}
}

func TestManifestInvalidMappings(t *testing.T) {
	t.Parallel()
	tests := map[string]func(*Manifest){
		"version":       func(m *Manifest) { m.Version++ },
		"identity":      func(m *Manifest) { m.ID = "../joey" },
		"language":      func(m *Manifest) { m.Language = "English" },
		"checksum":      func(m *Manifest) { m.Source.SHA256 = "not-a-checksum" },
		"source":        func(m *Manifest) { m.Source.Attribution = "" },
		"source URL":    func(m *Manifest) { m.Source.URL = "javascript:alert(1)" },
		"credentials":   func(m *Manifest) { m.Source.URL = "https://user:secret@example.org/voice.zip" },
		"unknown token": func(m *Manifest) { m.Cues["bust"] = []string{"absent"} },
		"empty cue":     func(m *Manifest) { m.Cues["bust"] = nil },
		"long cue":      func(m *Manifest) { m.Cues["bust"] = make([]string, 9) },
		"unsafe token":  func(m *Manifest) { m.Tokens["../bad"] = "bad.mp3" },
		"unsafe cue":    func(m *Manifest) { m.Cues["../bad"] = []string{"sample"} },
		"no preview":    func(m *Manifest) { m.Preview = nil },
		"bad preview":   func(m *Manifest) { m.Preview = []string{"absent"} },
	}
	for name, modify := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			manifest := testManifest()
			modify(&manifest)
			if err := manifest.Validate(); err == nil {
				t.Fatal("accepted invalid manifest")
			}
		})
	}
}

func TestManifestDecodeRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(testManifest())
	if err != nil {
		t.Fatal(err)
	}
	for name, input := range map[string]string{
		"malformed": "{", "trailing": string(data) + "{}",
		"unknown field": `{"executable":"evil.js"}`,
		"oversized":     strings.Repeat(" ", maxManifestBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := DecodeManifest(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid JSON input")
			}
		})
	}
}

func TestCatalogue(t *testing.T) {
	t.Parallel()
	joey := testManifest()
	daniel := testManifest()
	daniel.ID, daniel.Name, daniel.Language = "daniel", "Daniel", "de"
	vicki := testManifest()
	vicki.ID, vicki.Name, vicki.Language = "vicki", "Vicki", "de"
	catalogue, err := NewCatalogue([]Manifest{joey, daniel, vicki})
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogue.Callers) != 3 || len(catalogue.Effects) != 2 || len(catalogue.Animations) != 2 {
		t.Fatalf("unexpected catalogue sizes: %+v", catalogue)
	}
	for i, language := range []string{"en", "de", "de"} {
		if catalogue.Callers[i].Language != language || catalogue.Callers[i].Type != CallerBundle {
			t.Fatalf("incorrect caller language/type: %+v", catalogue.Callers[i])
		}
	}
	if catalogue.Effects[0].ID != "classic" || catalogue.Effects[1].ID != "quiet" ||
		catalogue.Animations[0].ID != "classic" || catalogue.Animations[1].ID != "minimal" {
		t.Fatal("independent built-in choices changed")
	}
	if _, err := NewCatalogue([]Manifest{joey, joey}); err == nil {
		t.Fatal("accepted duplicate caller IDs")
	}
	delete(daniel.Cues, "total.180")
	if _, err := NewCatalogue([]Manifest{daniel}); err == nil {
		t.Fatal("advertised a caller whose preview cue has no recording")
	}
	empty, err := NewCatalogue(nil)
	if err != nil || len(empty.Callers) != 0 || empty.Callers == nil ||
		len(empty.Effects) != 2 || len(empty.Animations) != 2 {
		t.Fatalf("no-media catalogue unavailable: %+v, %v", empty, err)
	}
}
