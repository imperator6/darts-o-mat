// Package callerimport prepares operator-supplied starter ZIPs without network
// access or extraction of source paths.
package callerimport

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

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
)

const (
	MaxArchiveBytes   = 160 << 20
	maxExpandedBytes  = 512 << 20
	maxClipBytes      = 20 << 20
	maxArchiveEntries = 50000
)

type Pack struct {
	Manifest presentation.Manifest
	Audio    map[string][]byte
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
			file.UncompressedSize64/(file.CompressedSize64+1) > 200 {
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
			// Optional source notes are not served or interpreted as instructions.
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
		Manifest: presentation.Manifest{
			Version: presentation.ManifestVersion, ID: profile.ID, Name: profile.Name, Language: profile.Language,
			Source: presentation.Source{
				URL: profile.URL, SHA256: profile.SHA256,
				Attribution: "darts-caller community starter archive",
				Conversion:  "darts-o-mat starter converter v1; first source variant; explicit cue mappings",
			},
			Tokens: map[string]string{}, Cues: map[string][]string{},
			Preview: []string{"total.180", "checkout.40", "win.match"},
		},
		Audio: map[string][]byte{},
	}
	token := func(key string) (string, error) {
		index, ok := keys[key]
		if !ok {
			return "", fmt.Errorf("missing source phrase %q", key)
		}
		id := "clip-" + strconv.Itoa(index)
		if _, exists := pack.Manifest.Tokens[id]; exists {
			return id, nil
		}
		file := audio[index]
		clip, err := readEntry(file, maxClipBytes)
		if err != nil {
			return "", err
		}
		if len(clip) == 0 {
			return "", fmt.Errorf("empty audio entry %q", file.Name)
		}
		filename := id + strings.ToLower(path.Ext(file.Name))
		pack.Manifest.Tokens[id] = filename
		pack.Audio[filename] = clip
		return id, nil
	}
	add := func(cue string, sourceKeys ...string) error {
		for _, key := range sourceKeys {
			if _, ok := keys[key]; !ok {
				pack.Skipped = append(pack.Skipped, cue)
				return nil
			}
		}
		var tokens []string
		for _, key := range sourceKeys {
			id, err := token(key)
			if err != nil {
				return err
			}
			tokens = append(tokens, id)
		}
		pack.Manifest.Cues[cue] = tokens
		return nil
	}
	for _, cue := range presentation.CallerCues() {
		var sourceKeys []string
		switch cue {
		case "dart.miss":
			sourceKeys = []string{"outside"}
		case "dart.bull":
			sourceKeys = []string{"bull"}
		case "dart.bullseye":
			sourceKeys = []string{"bullseye"}
		case "bust":
			sourceKeys = []string{"busted"}
		case "win.leg":
			sourceKeys = []string{"gameshot"}
		case "win.set":
			sourceKeys = []string{"setshot"}
		case "win.match":
			sourceKeys = []string{"matchshot"}
		default:
			kind, value, _ := strings.Cut(cue, ".")
			switch kind {
			case "total":
				sourceKeys = []string{value}
			case "checkout":
				sourceKeys = []string{"you_require", value}
			case "dart":
				number := value[1:]
				switch value[0] {
				case 's':
					sourceKeys = []string{number}
				case 'd':
					sourceKeys = []string{"double", number}
				case 't':
					sourceKeys = []string{"triple", number}
				}
				if _, exists := keys[value]; exists && value[0] != 's' {
					sourceKeys = []string{value}
				}
			}
		}
		if err := add(cue, sourceKeys...); err != nil {
			return Pack{}, err
		}
	}
	if err := pack.Manifest.Validate(); err != nil {
		return Pack{}, err
	}
	return pack, nil
}
