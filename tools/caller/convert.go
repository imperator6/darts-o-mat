// Command caller generates embedded filename mappings, never audio files.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	MaxArchiveBytes   = 160 << 20
	maxExpandedBytes  = 512 << 20
	maxClipBytes      = 20 << 20
	maxArchiveEntries = 50000
)

type source struct {
	URL         string            `json:"url"`
	SHA256      string            `json:"sha256"`
	Attribution string            `json:"attribution"`
	Project     string            `json:"project"`
	Catalogue   string            `json:"catalogue"`
	Terms       map[string]string `json:"terms,omitempty"`
}

type manifest struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Language string              `json:"language"`
	Source   source              `json:"source"`
	Cues     map[string][]string `json:"cues"`
}

type Pack struct {
	Manifest  manifest
	Directory string
	// Skipped lists the cues the source has no phrase for; they stay silent.
	Skipped []string
}

// checkedArchive never extracts source paths. Even unused entries are validated
// before any destination is created.
func checkedArchive(data []byte) ([]*zip.File, error) {
	if len(data) > MaxArchiveBytes {
		return nil, fmt.Errorf("archive exceeds compressed limit")
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	if err := validateEntries(reader.File); err != nil {
		return nil, err
	}
	return reader.File, nil
}

func validateEntries(files []*zip.File) error {
	if len(files) > maxArchiveEntries {
		return fmt.Errorf("too many archive entries")
	}
	seen := map[string]bool{}
	var total uint64
	for _, file := range files {
		name := strings.TrimSuffix(file.Name, "/")
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") ||
			strings.HasSuffix(name, ".") || file.Mode()&fs.ModeSymlink != 0 ||
			(!file.Mode().IsRegular() && !file.FileInfo().IsDir()) {
			return fmt.Errorf("unsafe archive entry %q", file.Name)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Errorf("ambiguous archive entry %q", name)
		}
		seen[key] = true
		if file.UncompressedSize64 > maxExpandedBytes || total > maxExpandedBytes-file.UncompressedSize64 {
			return fmt.Errorf("archive expansion exceeds limit")
		}
		total += file.UncompressedSize64
		if file.UncompressedSize64 > 1<<20 &&
			file.CompressedSize64 < file.UncompressedSize64/200 {
			return fmt.Errorf("excessive archive compression ratio")
		}
	}
	return nil
}

func readEntry(file *zip.File, limit int64) ([]byte, error) {
	if file.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("archive entry %q too large", file.Name)
	}
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("archive entry exceeds limit")
	}
	return data, nil
}

func convert(data []byte, profile Starter) (Pack, error) {
	outer, err := checkedArchive(data)
	if err != nil {
		return Pack{}, err
	}
	var csvFile, audioZip *zip.File
	terms := make(map[string]string)
	remaining := int64(1 << 20)
	for _, file := range outer {
		if file.FileInfo().IsDir() {
			continue
		}
		switch strings.ToLower(path.Ext(file.Name)) {
		case ".csv":
			if csvFile != nil {
				return Pack{}, fmt.Errorf("ambiguous source CSV")
			}
			csvFile = file
		case ".zip":
			if audioZip != nil {
				return Pack{}, fmt.Errorf("ambiguous source audio ZIP")
			}
			audioZip = file
		case ".txt":
			text, err := readEntry(file, remaining)
			if err != nil {
				return Pack{}, err
			}
			if !utf8.Valid(text) {
				return Pack{}, fmt.Errorf("invalid UTF-8 in %q", file.Name)
			}
			terms[file.Name] = string(text)
			remaining -= int64(len(text))
		default:
			return Pack{}, fmt.Errorf("unsupported outer entry %q", file.Name)
		}
	}
	if csvFile == nil || audioZip == nil {
		return Pack{}, fmt.Errorf("source needs one CSV and one audio ZIP")
	}
	csvData, err := readEntry(csvFile, 4<<20)
	if err != nil {
		return Pack{}, err
	}
	inner, err := readEntry(audioZip, MaxArchiveBytes)
	if err != nil {
		return Pack{}, err
	}
	files, err := checkedArchive(inner)
	if err != nil {
		return Pack{}, err
	}
	var audio []*zip.File
	directory := ""
	for _, file := range files {
		if file.FileInfo().IsDir() {
			continue
		}
		extension := strings.ToLower(path.Ext(file.Name))
		if extension != ".mp3" && extension != ".wav" {
			return Pack{}, fmt.Errorf("unsupported audio archive entry %q", file.Name)
		}
		parent := path.Dir(file.Name)
		if len(audio) > 0 && parent != directory {
			return Pack{}, fmt.Errorf("ambiguous audio ordering across directories")
		}
		directory = parent
		audio = append(audio, file)
	}
	sort.Slice(audio, func(i, j int) bool { return audio[i].Name < audio[j].Name })
	if !utf8.Valid(csvData) {
		return Pack{}, fmt.Errorf("source CSV is not UTF-8")
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvData, []byte{0xef, 0xbb, 0xbf})))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return Pack{}, err
	}
	if len(rows) == 0 || len(rows) != len(audio) {
		return Pack{}, fmt.Errorf("CSV/audio count mismatch: %d rows, %d files", len(rows), len(audio))
	}
	// Source variants use +1, +2, etc. Select the first CSV variant, never a
	// random phrase or last map assignment. Playback uses explicit mappings.
	keys := map[string]int{}
	for index, row := range rows {
		if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
			return Pack{}, fmt.Errorf("empty phrase at CSV row %d", index+1)
		}
		var rowKeys []string
		for _, key := range row[1:] {
			if key = strings.TrimSpace(key); key != "" {
				rowKeys = append(rowKeys, key)
			}
		}
		if len(rowKeys) == 0 {
			rowKeys = []string{strings.ToLower(row[0])}
		}
		for _, key := range rowKeys {
			key = strings.ToLower(strings.SplitN(key, "+", 2)[0])
			if _, exists := keys[key]; !exists {
				keys[key] = index
			}
		}
	}
	pack := Pack{
		Manifest: manifest{
			ID: profile.ID, Name: profile.Name, Language: profile.Language,
			Source: source{
				URL: profile.URL, SHA256: profile.SHA256,
				Attribution: "darts-caller community starter archive",
				Project:     ProjectURL, Catalogue: CatalogueURL, Terms: terms,
			},
			Cues: map[string][]string{},
		},
		Directory: directory,
	}
	if directory == "." || path.Base(directory) != directory {
		return Pack{}, fmt.Errorf("expected one top-level voice directory")
	}
	add := func(cue string, sourceKeys ...string) error {
		for _, key := range sourceKeys {
			if _, ok := keys[key]; !ok {
				pack.Skipped = append(pack.Skipped, cue)
				return nil
			}
		}
		var clips []string
		for _, key := range sourceKeys {
			file := audio[keys[key]]
			if file.UncompressedSize64 == 0 || file.UncompressedSize64 > maxClipBytes {
				return fmt.Errorf("invalid clip size: %q", file.Name)
			}
			clips = append(clips, path.Base(file.Name))
		}
		pack.Manifest.Cues[cue] = clips
		return nil
	}
	for _, field := range []string{"bull", "bullseye", "outside"} {
		if err := add("dart."+field, field); err != nil {
			return Pack{}, err
		}
	}
	for n := 1; n <= 20; n++ {
		number := strconv.Itoa(n)
		if err := add("dart."+number, number); err != nil {
			return Pack{}, err
		}
		for _, multiplier := range []string{"double", "triple"} {
			field := multiplier[:1] + number
			phrase := []string{multiplier, number}
			if _, ok := keys[field]; ok {
				phrase = []string{field}
			}
			if err := add("dart."+field, phrase...); err != nil {
				return Pack{}, err
			}
		}
	}
	for n := 0; n <= 180; n++ {
		value := strconv.Itoa(n)
		if err := add("total."+value, value); err != nil {
			return Pack{}, err
		}
		if n > 0 {
			if err := add("checkout."+value, "you_require", value); err != nil {
				return Pack{}, err
			}
		}
	}
	if err := add("bust", "busted"); err != nil {
		return Pack{}, err
	}
	if len(pack.Manifest.Cues) == 0 {
		return Pack{}, fmt.Errorf("no supported recordings")
	}
	return pack, nil
}
