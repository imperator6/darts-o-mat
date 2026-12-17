package callerimport

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Starter struct {
	ID, Name, Language, URL, SHA256 string
}

const (
	ProjectURL   = "https://github.com/Peschi90/darts-caller"
	CatalogueURL = "https://github.com/lbormann/darts-caller/blob/master/assets/caller_profiles.py"
)

// Archive identities are provenance, not permission to redistribute audio.
var starters = map[string]Starter{
	"joey": {
		"joey", "Joey", "en",
		"https://darts-downloads.peschi.org/soundfiles/en-US-Joey-Male-v9.zip",
		"1886e2ba7c221a3d39bb9578c665509fcd8a11f87c3a2b5b617f72d8edde5a22",
	},
	"daniel": {
		"daniel", "Daniel", "de",
		"https://darts-downloads.peschi.org/soundfiles/amazon/de-DE-Daniel-Male.zip",
		"b1af87ce1ec2c376478ee866c861cac086e0bc8c1d003fcaed43acac836a9ff2",
	},
	"vicki": {
		"vicki", "Vicki", "de",
		"https://darts-downloads.peschi.org/soundfiles/amazon/de-DE-Vicki-Female.zip",
		"7f31df6899d7d4192e0f782ba2d339e26f6fb0e73281a78d617eec7fa3a635db",
	},
}

// Starters returns copies in display order.
func Starters() []Starter {
	return []Starter{starters["joey"], starters["daniel"], starters["vicki"]}
}

func StarterByID(id string) (Starter, bool) {
	profile, ok := starters[id]
	return profile, ok
}

func recognize(data []byte, profiles []Starter) (Starter, error) {
	if len(data) > MaxArchiveBytes {
		return Starter{}, fmt.Errorf("source exceeds %d bytes", MaxArchiveBytes)
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	for _, profile := range profiles {
		if profile.SHA256 == hash {
			return profile, nil
		}
	}
	return Starter{}, fmt.Errorf("unsupported or incomplete ZIP: download an unchanged supported Joey, Daniel or Vicki archive")
}

// Convert recognizes a pinned source and converts only its mapped recordings.
func Convert(data []byte) (Pack, error) {
	profile, err := recognize(data, Starters())
	if err != nil {
		return Pack{}, err
	}
	return convert(data, profile)
}
