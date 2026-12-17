// Package assets embeds server presentation modules, never local recordings.
package assets

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed *.js
var modules embed.FS

func ServeModule(w http.ResponseWriter, r *http.Request) {
	name, ok := strings.CutPrefix(r.URL.Path, "/presentation/modules/")
	if !ok || strings.ContainsAny(name, "/\\") || !strings.HasSuffix(name, ".js") {
		http.NotFound(w, r)
		return
	}
	data, err := modules.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(data)
}
