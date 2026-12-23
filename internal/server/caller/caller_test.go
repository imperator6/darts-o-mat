package caller

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const manifest = `{"id":"joey","name":"Joey","language":"en","source":{},
	"cues":{"checkout.170":["need.wav","170.mp3"],"total.0":["zero.mp3"],"bust":["bust.mp3"]}}`

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func prepare(t *testing.T, dir, metadata string) string {
	t.Helper()
	p := filepath.Join(dir, "joey")
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, p, "caller.json", metadata)
	for _, name := range []string{"need.wav", "170.mp3", "zero.mp3", "bust.mp3"} {
		write(t, p, name, "clip")
	}
	return p
}

func TestOriginalFolders(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for folder, id := range map[string]string{
		"de-DE-Daniel-Male": "daniel", "de-DE-Vicki-Female": "vicki", "en-US-Joey-Male-v9": "joey",
	} {
		data, err := mappings.ReadFile("mappings/" + folder + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var v Voice
		if err := json.Unmarshal(data, &v); err != nil || v.ID != id || len(v.Cues["dart.t20"]) == 0 || len(v.Cues["checkout.170"]) != 2 {
			t.Fatalf("invalid mapping for %s: %v", folder, err)
		}
		p := filepath.Join(dir, folder)
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
		for _, phrase := range v.Cues {
			for _, clip := range phrase {
				write(t, p, clip, "clip")
			}
		}
		write(t, p, "unused.mp3", "unused")
	}
	lib := Discover(dir)
	t.Cleanup(lib.Close)
	if len(lib.Voices) != 3 {
		t.Fatalf("discovered %d original voices", len(lib.Voices))
	}
	for _, v := range lib.Voices {
		f, err := lib.Open(v.ID, v.Cues["dart.t20"][0])
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		if _, err := lib.Open(v.ID, "unused.mp3"); err == nil {
			t.Fatal("served unrelated audio")
		}
	}
}

func TestDiscover(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, "voice.zip", "not a pack")
	for _, path := range []string{"", dir} {
		lib := Discover(path)
		t.Cleanup(lib.Close)
		if len(lib.Voices) != 0 {
			t.Fatalf("unexpected voices for %q", path)
		}
	}
	p := prepare(t, dir, manifest)
	lib := Discover(dir)
	t.Cleanup(lib.Close)
	if len(lib.Voices) != 1 || !slices.Equal(lib.Voices[0].Cues["checkout.170"], []string{"need.wav", "170.mp3"}) {
		t.Fatalf("unexpected voices: %+v", lib.Voices)
	}
	if err := os.Remove(filepath.Join(p, "170.mp3")); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.Open("joey", "170.mp3"); err == nil {
		t.Fatal("served a removed clip")
	}
}

func TestMalformedPack(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"{", strings.Replace(manifest, "joey", "other", 1),
		strings.Replace(manifest, "{}", "null", 1), strings.Replace(manifest, "bust\"", "win\"", 1),
		strings.Replace(manifest, `["zero.mp3"]`, `[]`, 1),
		strings.Replace(manifest, "need.wav", "missing.wav", 1),
		strings.Replace(manifest, "need.wav", "../outside.wav", 1),
		strings.Replace(manifest, "need.wav", "caller.json", 1)} {
		dir := t.TempDir()
		write(t, dir, "outside.wav", "outside")
		prepare(t, dir, bad)
		lib := Discover(dir)
		t.Cleanup(lib.Close)
		if len(lib.Voices) != 0 {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestClipSymlink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := prepare(t, dir, manifest)
	lib := Discover(dir)
	t.Cleanup(lib.Close)
	write(t, dir, "outside.wav", "outside")
	path := filepath.Join(p, "need.wav")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "outside.wav"), path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := lib.Open("joey", "need.wav"); err == nil {
		t.Fatal("served symlink")
	}
	again := Discover(dir)
	t.Cleanup(again.Close)
	if len(again.Voices) != 0 {
		t.Fatal("indexed symlink")
	}
}
