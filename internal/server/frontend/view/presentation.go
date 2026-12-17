package view

import (
	"encoding/json"
	"log"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

// Examples of the caller folder setting; commands are not translated.
const (
	callerFlagExample   = "darts-o-mat -caller-dir /srv/darts-callers"
	callerEnvExample    = "DARTS_O_MAT_CALLER_DIR=/srv/darts-callers darts-o-mat"
	callerDockerExample = "docker run -p 3000:3000 -v darts-o-mat:/data -v /srv/darts-callers:/callers -e DARTS_O_MAT_CALLER_DIR=/callers darts-o-mat"
)

// JSON is passed as a normal templ attribute, never raw HTML or executable script.
func presentationSnapshot(v service.GameView) string {
	snapshot, err := presentation.Derive(v)
	if err != nil {
		log.Printf("game %d presentation: %v", v.Game.ID, err)
		return "{}"
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		log.Printf("game %d presentation encoding: %v", v.Game.ID, err)
		return "{}"
	}
	return string(data)
}
