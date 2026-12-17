package callerimport

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
)

func TestArchiveLimits(t *testing.T) {
	t.Parallel()
	t.Run("compressed", func(t *testing.T) {
		t.Parallel()
		if _, err := checkedArchive(make([]byte, MaxArchiveBytes+1)); err == nil {
			t.Fatal("accepted oversized archive")
		}
	})
	t.Run("entries", func(t *testing.T) {
		t.Parallel()
		if err := validateEntries(make([]*zip.File, maxArchiveEntries+1)); err == nil {
			t.Fatal("accepted excessive entry count")
		}
	})
	for name, sizes := range map[string][]uint64{
		"single expansion": {maxExpandedBytes + 1},
		"total expansion":  {maxExpandedBytes, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var files []*zip.File
			for i, size := range sizes {
				files = append(files, &zip.File{FileHeader: zip.FileHeader{
					Name: string(rune('a' + i)), UncompressedSize64: size, CompressedSize64: size,
				}})
			}
			if err := validateEntries(files); err == nil {
				t.Fatal("accepted excessive expanded size")
			}
		})
	}
	for _, limit := range []int64{4 << 20, maxClipBytes, MaxArchiveBytes} {
		t.Run(strconv.FormatInt(limit, 10), func(t *testing.T) {
			t.Parallel()
			file := &zip.File{FileHeader: zip.FileHeader{Name: "oversized", UncompressedSize64: uint64(limit + 1)}}
			if _, err := readEntry(file, limit); err == nil {
				t.Fatal("accepted oversized CSV, clip or nested archive")
			}
		})
	}
}

func TestEntryReadFailure(t *testing.T) {
	t.Parallel()
	data := fixtureZIP(t, []fixtureEntry{{name: "clip.mp3", data: []byte("a recording")}})
	files, err := checkedArchive(data)
	if err != nil {
		t.Fatal(err)
	}
	// Force the ZIP reader's real CRC check, without allocating oversized audio.
	files[0].CRC32 ^= 1
	if _, err := readEntry(files[0], maxClipBytes); err == nil {
		t.Fatal("accepted CRC failure")
	}
	files[0].CRC32 ^= 1
	if _, err := readEntry(files[0], 3); err == nil {
		t.Fatal("accepted bounded-read overflow")
	}
	if _, err := checkedArchive([]byte("partial ZIP")); err == nil {
		t.Fatal("accepted malformed ZIP")
	}
}

func TestRecognitionAndRegistry(t *testing.T) {
	t.Parallel()
	profiles := Starters()
	if len(profiles) != 3 || profiles[0].Language != "en" || profiles[1].Language != "de" {
		t.Fatal("incorrect starter profiles")
	}
	profiles[0].Name = "changed"
	profile, ok := StarterByID("joey")
	if !ok || profile.Name != "Joey" {
		t.Fatal("registry was mutable through a returned value")
	}
	if _, err := Convert([]byte("untrusted")); err == nil {
		t.Fatal("accepted unknown archive")
	}
	data := fixtureSource(t, fixtureKeys())
	hash := sha256.Sum256(data)
	profile.SHA256 = hex.EncodeToString(hash[:])
	if found, err := recognize(data, []Starter{profile}); err != nil || found.ID != "joey" {
		t.Fatal("recognition depends on filename or failed hash")
	}
}

func TestCSVAndOrdering(t *testing.T) {
	t.Parallel()
	inner := fixtureZIP(t, []fixtureEntry{
		{name: "voice/z.mp3", data: []byte("second")},
		{name: "voice/a.mp3", data: []byte("first")},
	})
	for _, csv := range [][]byte{
		[]byte(" \n"), {0xff}, []byte("\"unclosed"), []byte(" ;bull\nOther;matchshot\n"),
	} {
		t.Run(string(csv), func(t *testing.T) {
			t.Parallel()
			data := fixtureZIP(t, []fixtureEntry{{name: "phrases.csv", data: csv}, {name: "audio.zip", data: inner}})
			if _, err := convert(data, starters["joey"]); err == nil {
				t.Fatal("accepted invalid CSV")
			}
		})
	}
	sortedSource := fixtureZIP(t, []fixtureEntry{
		{name: "phrases.csv", data: []byte("\xef\xbb\xbf180;180\nRequire;you_require\n40;40\nMatch;matchshot\n")},
		{name: "audio.zip", data: fixtureZIP(t, []fixtureEntry{
			{name: "voice/d.mp3", data: []byte("match")},
			{name: "voice/c.mp3", data: []byte("forty")},
			{name: "voice/b.mp3", data: []byte("require")},
			{name: "voice/a.mp3", data: []byte("one-eighty")},
		})},
	})
	pack, err := convert(sortedSource, starters["joey"])
	if err != nil {
		t.Fatal(err)
	}
	token := pack.Manifest.Cues["total.180"][0]
	if string(pack.Audio[pack.Manifest.Tokens[token]]) != "one-eighty" {
		t.Fatal("audio was associated by ZIP insertion order")
	}
}
