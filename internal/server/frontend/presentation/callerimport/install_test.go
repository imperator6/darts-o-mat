package callerimport

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
)

func treeHashes(t *testing.T, directory string) map[string][32]byte {
	t.Helper()
	hashes := make(map[string][32]byte)
	err := filepath.WalkDir(directory, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(directory, name)
		if err != nil {
			return err
		}
		hashes[relative] = sha256.Sum256(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hashes
}

func TestInstallExclusive(t *testing.T) {
	t.Parallel()
	pack, err := convert(fixtureSource(t, fixtureKeys()), starters["joey"])
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	var group sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		group.Go(func() { results <- Install(pack, directory) })
	}
	group.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, ErrDestinationExists) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatal("competing installers did not exclusively claim the destination")
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 1 || entries[0].Name() != "joey" {
		t.Fatal("temporary staging was not cleaned")
	}
	library, err := presentation.OpenLibrary(directory)
	if err != nil {
		t.Fatal(err)
	}
	library.Close()
}

func TestPreparePreservesExistingAndInterruptedPacks(t *testing.T) {
	t.Parallel()
	for _, installed := range []bool{false, true} {
		t.Run(map[bool]string{false: "interrupted", true: "installed"}[installed], func(t *testing.T) {
			t.Parallel()
			directory := t.TempDir()
			data := fixtureSource(t, fixtureKeys())
			profile := fixtureProfile(data)
			writeFixture(t, directory, "source.zip", data)
			destination := filepath.Join(directory, profile.ID)
			if installed {
				pack, err := convert(data, profile)
				if err != nil {
					t.Fatal(err)
				}
				pack.Manifest.Name = "My own voice"
				if err := Install(pack, directory); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Mkdir(destination, 0700); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, destination, "operator-note.txt", []byte("do not remove"))
			// A leftover stage must never look like an installed pack.
			stage := filepath.Join(directory, ".caller-import-crashed")
			if err := os.Mkdir(stage, 0700); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, stage, "manifest.pending", []byte("{}"))
			before := treeHashes(t, directory)
			if err := os.Chmod(destination, 0500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(destination, 0700) })
			if err := os.Chmod(directory, 0500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(directory, 0700) })
			var result Report
			for range 2 {
				if err := prepare(directory, []Starter{profile}, func(r Report) { result = r }); err != nil {
					t.Fatal(err)
				}
			}
			if result.Installed || !strings.Contains(result.Message, "move it aside") {
				t.Fatalf("existing claim not preserved with retry guidance: %+v", result)
			}
			after := treeHashes(t, directory)
			if len(before) != len(after) {
				t.Fatal("files were added or deleted")
			}
			for name, hash := range before {
				if after[name] != hash {
					t.Fatalf("changed existing file %s", name)
				}
			}
			library, err := presentation.OpenLibrary(directory)
			if err != nil {
				t.Fatal(err)
			}
			defer library.Close()
			if got := len(library.Catalogue().Callers); got != map[bool]int{false: 0, true: 1}[installed] {
				t.Fatal("partial installation was advertised")
			}
		})
	}
}

func TestInstallPreservesDestinationLink(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	outside := t.TempDir()
	writeFixture(t, outside, "keep.txt", []byte("operator data"))
	if err := os.Symlink(outside, filepath.Join(directory, "joey")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	pack, err := convert(fixtureSource(t, fixtureKeys()), starters["joey"])
	if err != nil {
		t.Fatal(err)
	}
	if err := Install(pack, directory); !errors.Is(err, ErrDestinationExists) {
		t.Fatalf("existing link was not preserved: %v", err)
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 1 || entries[0].Name() != "keep.txt" {
		t.Fatal("wrote through destination link")
	}
}

func TestInstallRejectsMismatchedAudio(t *testing.T) {
	t.Parallel()
	pack, err := convert(fixtureSource(t, fixtureKeys()), starters["joey"])
	if err != nil {
		t.Fatal(err)
	}
	pack.Audio["../escape.mp3"] = []byte("not manifest data")
	if err := Install(pack, t.TempDir()); err == nil {
		t.Fatal("accepted unmapped audio")
	}
}
