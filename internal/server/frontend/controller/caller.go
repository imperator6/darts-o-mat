package controller

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sj14/darts-o-mat/internal/server/caller"
)

func (c *Controller) withVoices(next http.Handler) http.Handler {
	if len(c.callers.Voices) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(caller.WithVoices(r.Context(), c.callers.Voices)))
	})
}

func (c *Controller) callerCues(w http.ResponseWriter, r *http.Request) {
	for _, voice := range c.callers.Voices {
		if voice.ID == chi.URLParam(r, "voice") {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "private, no-store")
			json.NewEncoder(w).Encode(voice.Cues)
			return
		}
	}
	http.NotFound(w, r)
}

func (c *Controller) callerClip(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "file")
	f, err := c.callers.Open(chi.URLParam(r, "voice"), name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.HasSuffix(name, ".wav") {
		w.Header().Set("Content-Type", "audio/wav")
	} else {
		w.Header().Set("Content-Type", "audio/mpeg")
	}
	http.ServeContent(w, r, name, time.Time{}, f)
}
