package callerimport

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
)

func writeFixture(t *testing.T, directory, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func fixtureProfile(data []byte) Starter {
	profile := starters["joey"]
	sum := sha256.Sum256(data)
	profile.SHA256 = hex.EncodeToString(sum[:])
	return profile
}

func TestPrepareDiscovery(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	data := fixtureSource(t, fixtureKeys())
	profile := fixtureProfile(data)
	writeFixture(t, directory, "renamed.ZiP", data)
	writeFixture(t, directory, "a-broken.zip", []byte("partial"))
	writeFixture(t, directory, "not-a-zip.txt", data)
	if err := os.Mkdir(filepath.Join(directory, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(directory, "nested"), "voice.zip", data)
	var reports []Report
	if err := prepare(directory, []Starter{profile}, func(r Report) { reports = append(reports, r) }); err != nil {
		t.Fatal(err)
	}
	if len(reports) != 2 || reports[0].Input != "a-broken.zip" ||
		reports[0].Installed || !reports[1].Installed ||
		!slices.Equal(reports[1].Silent, []string{"win.set"}) {
		t.Fatalf("incorrect sorted preparation: %+v", reports)
	}
	before, err := os.ReadFile(filepath.Join(directory, "renamed.ZiP"))
	if err != nil || string(before) != string(data) {
		t.Fatal("source ZIP changed")
	}
	library, err := presentation.OpenLibrary(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer library.Close()
	if len(library.Catalogue().Callers) != 1 {
		t.Fatal("prepared voice was not discoverable")
	}
}

func TestPrepareNoConfiguration(t *testing.T) {
	t.Parallel()
	if err := Prepare("", func(Report) { t.Fatal("unconfigured preparation ran") }); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(filepath.Join(t.TempDir(), "absent"), nil); err == nil {
		t.Fatal("configured missing root must be a configuration error")
	}
}

func TestPrepareRejectsLinkedAndLargeInputs(t *testing.T) {
	t.Parallel()
	t.Run("link", func(t *testing.T) {
		t.Parallel()
		directory := t.TempDir()
		source := filepath.Join(t.TempDir(), "outside.zip")
		if err := os.WriteFile(source, []byte("outside"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(source, filepath.Join(directory, "voice.zip")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		var result Report
		if err := Prepare(directory, func(r Report) { result = r }); err != nil {
			t.Fatal(err)
		}
		if result.Installed || !strings.Contains(result.Message, "not a link") {
			t.Fatalf("linked input not rejected: %+v", result)
		}
	})
	t.Run("large", func(t *testing.T) {
		t.Parallel()
		directory := t.TempDir()
		file, err := os.Create(filepath.Join(directory, "large.zip"))
		if err != nil {
			t.Fatal(err)
		}
		err = file.Truncate(MaxArchiveBytes + 1)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		var result Report
		if err := Prepare(directory, func(r Report) { result = r }); err != nil {
			t.Fatal(err)
		}
		if result.Installed || !strings.Contains(result.Message, "within") {
			t.Fatal("oversized source accepted")
		}
	})
}
