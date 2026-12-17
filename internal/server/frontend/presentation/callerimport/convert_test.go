package callerimport

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

type fixtureEntry struct {
	name string
	data []byte
	mode fs.FileMode
}

func fixtureZIP(t *testing.T, entries []fixtureEntry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		if entry.mode != 0 {
			header.SetMode(entry.mode)
		}
		file, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func fixtureSource(t *testing.T, keys []string) []byte {
	t.Helper()
	var text bytes.Buffer
	text.Write([]byte{0xef, 0xbb, 0xbf})
	csvWriter := csv.NewWriter(&text)
	csvWriter.Comma = ';'
	var audio []fixtureEntry
	for index, key := range keys {
		if err := csvWriter.Write([]string{"phrase " + key, key}); err != nil {
			t.Fatal(err)
		}
		audio = append(audio, fixtureEntry{
			name: fmt.Sprintf("voice/clip-%05d.mp3", index), data: []byte("fixture " + key),
		})
	}
	csvWriter.Flush()
	return fixtureZIP(t, []fixtureEntry{
		{name: "phrases.csv", data: text.Bytes()},
		{name: "voice.zip", data: fixtureZIP(t, audio)},
	})
}

func fixtureKeys() []string {
	keys := []string{"outside", "bull", "bullseye", "busted", "you_require", "gameshot", "matchshot"}
	for number := 0; number <= 180; number++ {
		// Exercise the source's +suffix variants, including first-choice stability.
		keys = append(keys, strconv.Itoa(number)+"+1", strconv.Itoa(number)+"+2")
	}
	return append(keys, "double", "triple")
}

func TestConvertSkipsMissingPhrases(t *testing.T) {
	t.Parallel()
	data := fixtureSource(t, fixtureKeys())
	pack, err := convert(data, starters["joey"])
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pack.Skipped, []string{"win.set"}) {
		t.Fatalf("want only win.set skipped: %v", pack.Skipped)
	}
	if _, ok := pack.Manifest.Cues["win.set"]; ok {
		t.Fatal("a cue without a source phrase must stay silent")
	}
	if len(pack.Manifest.Cues["checkout.40"]) != 2 || len(pack.Manifest.Cues["dart.d20"]) != 2 {
		t.Fatal("expected deterministic multi-token utterances")
	}
	total := pack.Manifest.Cues["total.180"][0]
	if got := string(pack.Audio[pack.Manifest.Tokens[total]]); got != "fixture 180+1" {
		t.Fatalf("wrong ordered source row: %s", got)
	}
	output := t.TempDir()
	if err := Install(pack, output); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(output, "joey", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if err := Install(pack, output); err == nil {
		t.Fatal("must not overwrite an installed pack")
	}
}

func TestConvertComplete(t *testing.T) {
	t.Parallel()
	pack, err := convert(fixtureSource(t, append(fixtureKeys(), "setshot")), starters["daniel"])
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Skipped) != 0 || pack.Manifest.Language != "de" {
		t.Fatal("complete source should not skip cues")
	}
}

func TestArchiveRejectsUnsafeEntries(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"../escape.mp3", "/absolute.mp3", "C:/file.mp3", "voice\\escape.mp3"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := checkedArchive(fixtureZIP(t, []fixtureEntry{{name: name}})); err == nil {
				t.Fatal("accepted unsafe path")
			}
		})
	}
	t.Run("symlink", func(t *testing.T) {
		t.Parallel()
		if _, err := checkedArchive(fixtureZIP(t, []fixtureEntry{{name: "link", mode: fs.ModeSymlink | 0777}})); err == nil {
			t.Fatal("accepted link")
		}
	})
	t.Run("ambiguous-order", func(t *testing.T) {
		t.Parallel()
		data := fixtureZIP(t, []fixtureEntry{{name: "a.mp3"}, {name: "A.mp3"}})
		if _, err := checkedArchive(data); err == nil {
			t.Fatal("accepted case-ambiguous entries")
		}
	})
	t.Run("expansion", func(t *testing.T) {
		t.Parallel()
		data := fixtureZIP(t, []fixtureEntry{{name: "huge.mp3", data: bytes.Repeat([]byte{0}, 2<<20)}})
		if _, err := checkedArchive(data); err == nil {
			t.Fatal("accepted excessive expansion")
		}
	})
}

func TestConvertRejectsMismatchAndUnsupportedContent(t *testing.T) {
	t.Parallel()
	for _, entries := range [][]fixtureEntry{
		{{name: "phrases.csv", data: []byte("Bull;bull\n")}, {name: "audio.zip", data: fixtureZIP(t, nil)}},
		{{name: "one.csv"}, {name: "two.csv"}},
		{{name: "run.exe"}},
		{{name: "phrases.csv"}, {name: "audio.zip", data: fixtureZIP(t, []fixtureEntry{{name: "run.exe"}})}},
		{{name: "phrases.csv"}, {name: "audio.zip", data: fixtureZIP(t, []fixtureEntry{{name: "a/1.mp3"}, {name: "b/2.mp3"}})}},
	} {
		t.Run(entries[0].name+strconv.Itoa(len(entries)), func(t *testing.T) {
			t.Parallel()
			if _, err := convert(fixtureZIP(t, entries), starters["joey"]); err == nil {
				t.Fatal("accepted invalid source")
			}
		})
	}
}
