package presentation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func writePack(t *testing.T, directory string, manifest Manifest) {
	t.Helper()
	pack := filepath.Join(directory, manifest.ID)
	if err := os.MkdirAll(filepath.Join(pack, "audio"), 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, "audio", "sample.mp3"), []byte("fixture recording"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLibrary(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	manifest := testManifest()
	writePack(t, directory, manifest)
	if err := os.WriteFile(filepath.Join(directory, manifest.ID, "secret.zip"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	library, err := OpenLibrary(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { library.Close() })
	caller := library.Catalogue().Callers[0]
	if caller.Tokens["sample"] != "/presentation/callers/joey/sample" {
		t.Fatalf("missing public token mapping: %+v", caller)
	}
	for _, tt := range []struct {
		token  string
		status int
	}{
		{"sample", http.StatusOK}, {"manifest.json", http.StatusNotFound},
		{"secret.zip", http.StatusNotFound}, {"../audio/sample.mp3", http.StatusNotFound},
		{"audio/sample.mp3", http.StatusNotFound},
	} {
		t.Run(tt.token, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			library.ServeClip(w, httptest.NewRequest("GET", "/", nil), "joey", tt.token)
			if w.Code != tt.status {
				t.Fatalf("status %d, want %d", w.Code, tt.status)
			}
			if tt.status == http.StatusOK && (w.Body.String() != "fixture recording" ||
				w.Header().Get("Content-Type") != "audio/mpeg") {
				t.Fatalf("unexpected recording: %v %q", w.Header(), w.Body)
			}
		})
	}
	t.Run("range", func(t *testing.T) {
		t.Parallel()
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Range", "bytes=0-6")
		w := httptest.NewRecorder()
		library.ServeClip(w, r, "joey", "sample")
		if w.Code != http.StatusPartialContent || w.Body.String() != "fixture" {
			t.Fatalf("range response: %d %q", w.Code, w.Body)
		}
	})
}

func TestLibraryWithoutMedia(t *testing.T) {
	t.Parallel()
	for _, directory := range []string{"", t.TempDir()} {
		library, err := OpenLibrary(directory)
		if err != nil {
			t.Fatal(err)
		}
		defer library.Close()
		catalogue := library.Catalogue()
		if len(catalogue.Callers) != 0 || len(catalogue.Effects) != 2 || len(catalogue.Animations) != 2 {
			t.Fatalf("unexpected no-media catalogue: %+v", catalogue)
		}
	}
}

func TestLibraryRejectsInvalidFiles(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"missing", "empty", "large", "directory", "manifest-link", "audio-link", "duplicate-id"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			directory := t.TempDir()
			manifest := testManifest()
			writePack(t, directory, manifest)
			filename := filepath.Join(directory, "joey", "audio", "sample.mp3")
			switch kind {
			case "manifest-link", "audio-link":
				if kind == "manifest-link" {
					filename = filepath.Join(directory, "joey", "manifest.json")
				}
				target := filename + ".original"
				if err := os.Rename(filename, target); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, filename); err != nil {
					t.Skipf("symlinks require OS permission: %v", err)
				}
			case "missing", "directory":
				if err := os.Remove(filename); err != nil {
					t.Fatal(err)
				}
				if kind == "directory" {
					if err := os.Mkdir(filename, 0700); err != nil {
						t.Fatal(err)
					}
				}
			case "empty", "large":
				file, err := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC, 0600)
				if err != nil {
					t.Fatal(err)
				}
				if kind == "large" {
					err = file.Truncate(maxClipBytes + 1)
				}
				file.Close()
				if err != nil {
					t.Fatal(err)
				}
			case "duplicate-id":
				other := filepath.Join(directory, "second")
				if err := os.Mkdir(other, 0700); err != nil {
					t.Fatal(err)
				}
				data, _ := json.Marshal(manifest)
				if err := os.WriteFile(filepath.Join(other, "manifest.json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			library, err := OpenLibrary(directory)
			if err == nil {
				library.Close()
				t.Fatalf("accepted %s", kind)
			}
		})
	}
}
