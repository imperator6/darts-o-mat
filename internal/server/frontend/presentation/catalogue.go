package presentation

import "fmt"

type BundleType string

const (
	CallerBundle    BundleType = "caller"
	EffectsBundle   BundleType = "effects"
	AnimationBundle BundleType = "animation"
)

// Bundle advertises trusted application treatments or a validated local caller.
// Built-in Name values are translation keys; caller names and source are data.
type Bundle struct {
	ID       string              `json:"id"`
	Name     string              `json:"name"`
	Type     BundleType          `json:"type"`
	Language string              `json:"language,omitempty"`
	Source   Source              `json:"source"`
	Cues     map[string][]string `json:"cues"`
	Preview  []string            `json:"preview,omitempty"`
	Tokens   map[string]string   `json:"tokens,omitempty"`
}

type Catalogue struct {
	Version    int      `json:"version"`
	Callers    []Bundle `json:"callers"`
	Effects    []Bundle `json:"effects"`
	Animations []Bundle `json:"animations"`
}

// NewCatalogue never advertises an absent starter voice. Installed manifests
// determine caller availability independently of the two built-in catalogues.
func NewCatalogue(manifests []Manifest) (Catalogue, error) {
	catalogue := Catalogue{
		Version:    1,
		Callers:    []Bundle{},
		Effects:    []Bundle{builtIn(EffectsBundle, "classic"), builtIn(EffectsBundle, "quiet")},
		Animations: []Bundle{builtIn(AnimationBundle, "classic"), builtIn(AnimationBundle, "minimal")},
	}
	seen := make(map[string]bool)
	for _, manifest := range manifests {
		if err := manifest.Validate(); err != nil {
			return Catalogue{}, err
		}
		if seen[manifest.ID] {
			return Catalogue{}, fmt.Errorf("duplicate caller ID %q", manifest.ID)
		}
		seen[manifest.ID] = true
		tokens := make(map[string]string, len(manifest.Tokens))
		for token := range manifest.Tokens {
			tokens[token] = "/presentation/callers/" + manifest.ID + "/" + token
		}
		catalogue.Callers = append(catalogue.Callers, Bundle{
			ID: manifest.ID, Name: manifest.Name, Type: CallerBundle,
			Language: manifest.Language, Source: manifest.Source,
			Cues: manifest.Cues, Preview: manifest.Preview, Tokens: tokens,
		})
	}
	return catalogue, nil
}

func builtIn(kind BundleType, id string) Bundle {
	cues := make(map[string][]string)
	keys := []string{"dart", "double", "triple", "hit", "miss", "bull", "bullseye",
		"visit.180", "visit.high", "bust", "takeout", "win.leg", "win.set", "win.match"}
	if kind == AnimationBundle {
		keys = []string{"visit.180", "visit.high", "bust", "win.leg", "win.set", "win.match"}
	}
	for _, cue := range keys {
		cues[cue] = []string{id + "." + cue}
	}
	return Bundle{
		ID: id, Name: id, Type: kind, Cues: cues,
		Source: Source{Attribution: "darts-o-mat", Terms: "AGPL-3.0"},
	}
}
