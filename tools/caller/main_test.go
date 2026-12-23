package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func archive(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range entries {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPreparePack(t *testing.T) {
	t.Parallel()
	profile := starters["joey"]
	var previous []byte
	for range 2 {
		data := archive(t, map[string]string{
			"terms.txt": "Credit the speaker. Private use only.",
			"calls.csv": "Require;you_require\nForty;40+1\nOther;40+2\nBust;busted\nWon;gameshot\n",
			"audio.zip": string(archive(t, map[string]string{
				"Voice/AM-0.wav": "require", "Voice/b.mp3": "forty", "Voice/c.mp3": "other", "Voice/d.wav": "bust", "Voice/e.wav": "won",
			})),
		})
		pack, err := convert(data, profile)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string][]string{
			"checkout.40": {"AM-0.wav", "b.mp3"},
			"total.40":    {"b.mp3"}, "bust": {"d.wav"},
		}
		if !reflect.DeepEqual(pack.Manifest.Cues, want) || !slices.Contains(pack.Skipped, "checkout.41") {
			t.Fatalf("incorrect mappings: %v", pack.Manifest.Cues)
		}
		dir := t.TempDir()
		if err := writeMapping(pack, dir); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "Voice.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m manifest
		if err := json.Unmarshal(b, &m); err != nil || m.Source.URL != profile.URL ||
			m.Source.SHA256 != profile.SHA256 || m.Source.Attribution == "" ||
			m.Source.Terms["terms.txt"] != "Credit the speaker. Private use only." {
			t.Fatalf("lost credits: %s", b)
		}
		if previous != nil && !bytes.Equal(previous, b) {
			t.Fatal("manifest changed between runs")
		}
		previous = b
		if err := writeMapping(pack, dir); !errors.Is(err, os.ErrExist) {
			t.Fatalf("reinstall: %v", err)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
			t.Fatal("expected only the mapping")
		}
	}
}

func TestRejectedArchives(t *testing.T) {
	t.Parallel()
	if _, err := recognize([]byte("unknown")); err == nil {
		t.Fatal("accepted unknown source")
	}
	if err := validateEntries([]*zip.File{{FileHeader: zip.FileHeader{Name: "large", UncompressedSize64: maxExpandedBytes + 1}}}); err == nil {
		t.Fatal("accepted excessive expansion")
	}
	for _, files := range []map[string]string{
		{"../a.wav": "a"}, {"a.wav": "a", "A.WAV": "b"}, {"a.wav": "a", "b.wav": "b"},
		{"a.exe": "a"}, {"a.mp3": ""},
	} {
		data := archive(t, map[string]string{"calls.csv": "Zero;0\n", "audio.zip": string(archive(t, files))})
		if _, err := convert(data, starters["joey"]); err == nil {
			t.Errorf("accepted %v", files)
		}
	}
}
