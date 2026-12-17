package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation/callerimport"
)

func TestCallerStartup(t *testing.T) {
	t.Parallel()
	t.Run("unconfigured", func(t *testing.T) {
		t.Parallel()
		library, err := openCallers("", func(callerimport.Report) { t.Fatal("preparation without configuration") })
		if err != nil {
			t.Fatal(err)
		}
		defer library.Close()
		if len(library.Catalogue().Callers) != 0 {
			t.Fatal("unexpected recordings")
		}
	})
	t.Run("invalid ZIP is contained", func(t *testing.T) {
		t.Parallel()
		directory := t.TempDir()
		if err := os.WriteFile(filepath.Join(directory, "partial.zip"), []byte("partial"), 0600); err != nil {
			t.Fatal(err)
		}
		count := 0
		library, err := openCallers(directory, func(result callerimport.Report) {
			count++
			if result.Installed || result.Message == "" {
				t.Fatal("invalid source was not reported")
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		defer library.Close()
		if count != 1 {
			t.Fatal("ZIP not inspected")
		}
	})
	t.Run("installed manifest validation remains strict", func(t *testing.T) {
		t.Parallel()
		directory := t.TempDir()
		pack := filepath.Join(directory, "existing")
		if err := os.Mkdir(pack, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pack, "manifest.json"), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		if library, err := openCallers(directory, nil); err == nil {
			library.Close()
			t.Fatal("invalid existing manifest must still fail startup")
		}
	})
}
