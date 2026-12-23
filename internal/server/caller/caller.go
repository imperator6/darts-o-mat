// Package caller indexes locally installed voices once at server startup.
package caller

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"regexp"
	"strings"
)

type Voice struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Language string              `json:"language"`
	Cues     map[string][]string `json:"cues"`
}

type voicesKey struct{}

func WithVoices(ctx context.Context, voices []Voice) context.Context {
	return context.WithValue(ctx, voicesKey{}, voices)
}

func Voices(ctx context.Context) []Voice {
	voices, _ := ctx.Value(voicesKey{}).([]Voice)
	return voices
}

type Library struct {
	Voices []Voice
	packs  map[string]pack
}

type pack struct {
	root  *os.Root
	files map[string]bool
}

//go:embed mappings/*.json
var mappings embed.FS

var (
	voiceID  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	clipName = regexp.MustCompile(`^[A-Za-z0-9_.-]+\.(mp3|wav)$`)
	cueName  = regexp.MustCompile(`^(bust|total\.0|(total|checkout)\.([1-9][0-9]?|1[0-7][0-9]|180)|dart\.(bull|bullseye|outside|[dt]?([1-9]|1[0-9]|20)))$`)
)

// Discover skips broken packs without disabling other voices or built-in sounds.
func Discover(dir string) *Library {
	lib := &Library{packs: make(map[string]pack)}
	if dir == "" {
		return lib
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		log.Printf("caller: %v", err)
		return lib
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		log.Printf("caller: %v", err)
		return lib
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := entry.Name()
		data, err := mappings.ReadFile("mappings/" + dir + ".json")
		if err != nil && !voiceID.MatchString(dir) {
			continue
		}
		p, err := root.OpenRoot(dir)
		if err != nil {
			log.Printf("caller %q: %v", dir, err)
			continue
		}
		v, files, err := readVoice(p, dir, data)
		if err != nil {
			p.Close()
			log.Printf("caller %q: %v", dir, err)
			continue
		}
		if _, exists := lib.packs[v.ID]; exists {
			p.Close()
			log.Printf("caller %q: duplicate voice %q", dir, v.ID)
			continue
		}
		lib.Voices = append(lib.Voices, v)
		lib.packs[v.ID] = pack{p, files}
	}
	return lib
}

func (lib *Library) Close() {
	for _, p := range lib.packs {
		p.root.Close()
	}
}

func readVoice(root *os.Root, dir string, data []byte) (Voice, map[string]bool, error) {
	var manifest struct {
		Voice
		Source map[string]json.RawMessage `json:"source"`
	}
	var expectedID string
	if data == nil {
		info, err := root.Lstat("caller.json")
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return Voice{}, nil, fmt.Errorf("missing or invalid caller.json")
		}
		data, err = root.ReadFile("caller.json")
		if err != nil {
			return Voice{}, nil, err
		}
		expectedID = dir
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Voice{}, nil, err
	}
	v := manifest.Voice
	if !voiceID.MatchString(v.ID) || (expectedID != "" && v.ID != expectedID) || strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Language) == "" || manifest.Source == nil || len(v.Cues) == 0 {
		return Voice{}, nil, fmt.Errorf("invalid voice metadata")
	}
	files := make(map[string]bool)
	for cue, phrase := range v.Cues {
		if !cueName.MatchString(cue) || len(phrase) == 0 {
			return Voice{}, nil, fmt.Errorf("invalid cue %q", cue)
		}
		for _, name := range phrase {
			if files[name] {
				continue
			}
			if !clipName.MatchString(name) || !regularClip(root, name) {
				return Voice{}, nil, fmt.Errorf("invalid clip %q", name)
			}
			files[name] = true
		}
	}
	return v, files, nil
}

func regularClip(root *os.Root, name string) bool {
	info, err := root.Lstat(name)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func (lib *Library) Open(voice, name string) (*os.File, error) {
	p := lib.packs[voice]
	if !p.files[name] || !regularClip(p.root, name) {
		return nil, fs.ErrNotExist
	}
	return p.root.Open(name)
}
