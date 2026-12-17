package presentation

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

const ManifestVersion = 1

const maxManifestBytes = 1 << 20

// Source describes supplied provenance, not permission to redistribute audio.
type Source struct {
	URL         string `json:"url"`
	SHA256      string `json:"sha256"`
	Attribution string `json:"attribution"`
	Terms       string `json:"terms,omitempty"`
	Conversion  string `json:"conversion"`
}

// Manifest is data only. Tokens name pack-relative recordings; cues contain
// ordered token IDs, never URLs, expressions or executable behavior.
type Manifest struct {
	Version  int                 `json:"version"`
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Language string              `json:"language"`
	Source   Source              `json:"source"`
	Tokens   map[string]string   `json:"tokens"`
	Cues     map[string][]string `json:"cues"`
	Preview  []string            `json:"preview"`
}

func DecodeManifest(r io.Reader) (Manifest, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxManifestBytes+1))
	if err != nil {
		return Manifest{}, fmt.Errorf("read caller manifest: %w", err)
	}
	if len(data) > maxManifestBytes {
		return Manifest{}, fmt.Errorf("caller manifest exceeds %d bytes", maxManifestBytes)
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode caller manifest: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return Manifest{}, fmt.Errorf("caller manifest must contain one JSON object")
	}
	if err := manifest.Validate(); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func (m Manifest) Validate() error {
	if m.Version != ManifestVersion {
		return fmt.Errorf("unsupported caller manifest version %d", m.Version)
	}
	if !validID(m.ID) || !validText(m.Name) {
		return fmt.Errorf("invalid caller identity")
	}
	// Languages use the same primary language codes as the interfaces. A future
	// language can be added without coupling it to a speech provider or UI locale.
	if len(m.Language) != 2 || m.Language[0] < 'a' || m.Language[0] > 'z' ||
		m.Language[1] < 'a' || m.Language[1] > 'z' {
		return fmt.Errorf("invalid caller language %q", m.Language)
	}
	hash, err := hex.DecodeString(m.Source.SHA256)
	sourceURL, urlErr := url.Parse(m.Source.URL)
	if err != nil || len(hash) != 32 || !validText(m.Source.URL) ||
		urlErr != nil || sourceURL.Host == "" ||
		(sourceURL.Scheme != "https" && sourceURL.Scheme != "http") ||
		sourceURL.User != nil || !validText(m.Source.Attribution) || !validText(m.Source.Conversion) {
		return fmt.Errorf("incomplete caller source metadata")
	}
	if len(m.Tokens) == 0 || len(m.Tokens) > 1024 || len(m.Cues) > 1024 {
		return fmt.Errorf("invalid caller vocabulary size")
	}
	for token, filename := range m.Tokens {
		if !validID(token) || !validAudioPath(filename) {
			return fmt.Errorf("invalid caller token %q path %q", token, filename)
		}
	}
	for cue, tokens := range m.Cues {
		if !validCue(cue) || len(tokens) == 0 || len(tokens) > 8 {
			return fmt.Errorf("invalid caller cue %q", cue)
		}
		for _, token := range tokens {
			if _, ok := m.Tokens[token]; !ok {
				return fmt.Errorf("caller cue %q references missing token %q", cue, token)
			}
		}
	}
	if len(m.Preview) == 0 || len(m.Preview) > 8 {
		return fmt.Errorf("caller must define one to eight preview cues")
	}
	for _, cue := range m.Preview {
		if _, ok := m.Cues[cue]; !ok {
			return fmt.Errorf("caller preview references missing cue %q", cue)
		}
	}
	return nil
}

// CallerCues defines the portable X01 vocabulary. A pack maps the cues it has a
// recording for; the others stay silent. Singles may use the number recording
// alone; doubles/triples and checkouts may concatenate tokens. The three outcome
// cues deliberately remain distinct.
func CallerCues() []string {
	cues := []string{"dart.miss", "dart.bull", "dart.bullseye", "bust", "win.leg", "win.set", "win.match"}
	for score := 0; score <= 180; score++ {
		cues = append(cues, "total."+strconv.Itoa(score))
		if score > 0 {
			cues = append(cues, "checkout."+strconv.Itoa(score))
		}
	}
	for number := 1; number <= 20; number++ {
		for _, multiplier := range []string{"s", "d", "t"} {
			cues = append(cues, "dart."+multiplier+strconv.Itoa(number))
		}
	}
	return cues
}

func validID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func validCue(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if !validID(part) {
			return false
		}
	}
	return true
}

func validText(s string) bool {
	return strings.TrimSpace(s) != "" && len(s) <= 4096 && utf8.ValidString(s) &&
		!strings.ContainsAny(s, "\x00\r\n")
}

func validAudioPath(filename string) bool {
	if !fs.ValidPath(filename) || len(filename) > 240 {
		return false
	}
	for _, c := range filename {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' || strings.ContainsRune("-_./", c)) {
			return false
		}
	}
	for _, part := range strings.Split(filename, "/") {
		if strings.HasSuffix(part, ".") {
			return false
		}
		base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		switch base {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
			"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
			return false
		}
	}
	extension := strings.ToLower(path.Ext(filename))
	return extension == ".mp3" || extension == ".wav"
}
