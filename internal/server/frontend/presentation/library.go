package presentation

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

const maxClipBytes = 20 << 20

type recording struct {
	file *os.File
	info fs.FileInfo
	mime string
}

// Library pins validated recordings until shutdown. Requests never resolve a
// supplied filename or reopen a path that could have been replaced with a link.
// Each request gets an independent section reader, including concurrent ranges.
type Library struct {
	catalogue Catalogue
	clips     map[string]map[string]recording
}

// OpenLibrary discovers immediate pack directories. An empty configuration needs
// no directory and advertises only the built-in effects and animations.
func OpenLibrary(directory string) (*Library, error) {
	library := &Library{clips: make(map[string]map[string]recording)}
	var manifests []Manifest
	if directory != "" {
		root, err := os.OpenRoot(directory)
		if err != nil {
			return nil, fmt.Errorf("open caller directory: %w", err)
		}
		defer root.Close()
		dir, err := root.Open(".")
		if err != nil {
			return nil, err
		}
		entries, err := dir.ReadDir(-1)
		dir.Close()
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			// A symlinked pack is never followed.
			if !entry.IsDir() {
				continue
			}
			manifest, found, err := library.loadPack(root, entry.Name())
			if err != nil {
				library.Close()
				return nil, fmt.Errorf("caller directory %q: %w", entry.Name(), err)
			}
			if found {
				manifests = append(manifests, manifest)
			}
		}
	}
	catalogue, err := NewCatalogue(manifests)
	if err != nil {
		library.Close()
		return nil, err
	}
	library.catalogue = catalogue
	return library, nil
}

func (l *Library) loadPack(parent *os.Root, name string) (Manifest, bool, error) {
	root, err := parent.OpenRoot(name)
	if err != nil {
		return Manifest{}, false, err
	}
	defer root.Close()
	if _, err := root.Lstat("manifest.json"); os.IsNotExist(err) {
		// Incomplete installations and unrelated directories aren't packs.
		return Manifest{}, false, nil
	}
	file, _, err := openRegular(root, "manifest.json", maxManifestBytes)
	if err != nil {
		return Manifest{}, false, err
	}
	manifest, err := DecodeManifest(file)
	file.Close()
	if err != nil {
		return Manifest{}, false, err
	}
	if _, exists := l.clips[manifest.ID]; exists {
		return Manifest{}, false, fmt.Errorf("duplicate caller ID %q", manifest.ID)
	}
	clips := make(map[string]recording)
	// Register first so Close also cleans up a partially opened pack on error.
	l.clips[manifest.ID] = clips
	for token, filename := range manifest.Tokens {
		file, info, err := openRegular(root, filename, maxClipBytes)
		if err != nil {
			return Manifest{}, false, fmt.Errorf("token %q: %w", token, err)
		}
		mime := "audio/mpeg"
		if strings.EqualFold(path.Ext(filename), ".wav") {
			mime = "audio/wav"
		}
		clips[token] = recording{file: file, info: info, mime: mime}
	}
	return manifest, true, nil
}

func openRegular(root *os.Root, filename string, limit int64) (*os.File, fs.FileInfo, error) {
	// Root prevents escapes even if a directory is concurrently replaced.
	// Lstat rejects links in every component of the installed path.
	parts := strings.Split(filename, "/")
	var expected fs.FileInfo
	for i := range parts {
		info, err := root.Lstat(strings.Join(parts[:i+1], "/"))
		if err != nil {
			return nil, nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, nil, fmt.Errorf("links are not caller files")
		}
		expected = info
	}
	file, err := root.Open(filename)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if !os.SameFile(expected, info) || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		file.Close()
		return nil, nil, fmt.Errorf("caller file must be regular, nonempty and at most %d bytes", limit)
	}
	return file, info, nil
}

func (l *Library) Catalogue() Catalogue {
	return l.catalogue
}

func (l *Library) ServeClip(w http.ResponseWriter, r *http.Request, caller, token string) {
	clip, ok := l.clips[caller][token]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", clip.mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Recordings can be replaced at a restart without changing their IDs.
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, clip.info.Name(), clip.info.ModTime(),
		io.NewSectionReader(clip.file, 0, clip.info.Size()))
}

func (l *Library) Close() error {
	var first error
	for _, clips := range l.clips {
		for _, clip := range clips {
			if err := clip.file.Close(); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}
