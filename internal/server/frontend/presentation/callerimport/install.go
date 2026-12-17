package callerimport

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"sort"
)

var ErrDestinationExists = errors.New("caller destination already exists")

// Install prepares private files in owned staging, then claims a new destination.
// A manifest is linked into place last, atomically and without replacement.
func Install(pack Pack, directory string) error {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return err
	}
	defer root.Close()
	return install(pack, root)
}

func install(pack Pack, root *os.Root) error {
	if err := pack.Manifest.Validate(); err != nil {
		return err
	}
	names := make([]string, 0, len(pack.Audio))
	used := make(map[string]bool)
	for _, name := range pack.Manifest.Tokens {
		// Converter output is flat; source paths are never used as destinations.
		if path.Base(name) != name || len(pack.Audio[name]) == 0 || len(pack.Audio[name]) > maxClipBytes {
			return fmt.Errorf("invalid prepared audio %q", name)
		}
		used[name] = true
	}
	if len(used) != len(pack.Audio) {
		return fmt.Errorf("prepared audio does not match manifest tokens")
	}
	for name := range pack.Audio {
		names = append(names, name)
	}
	sort.Strings(names)
	stage := ".caller-import-" + rand.Text()
	if err := root.Mkdir(stage, 0700); err != nil {
		return err
	}
	// This unique directory belongs only to this attempt, never to an operator.
	defer root.RemoveAll(stage)
	staging, err := root.OpenRoot(stage)
	if err != nil {
		return err
	}
	defer staging.Close()
	for _, name := range names {
		if err := writeNew(staging, name, pack.Audio[name]); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(pack.Manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := writeNew(staging, "manifest.pending", append(data, '\n')); err != nil {
		return err
	}
	// Validation has finished before claiming a stable ID. A crash after this
	// point may leave an incomplete claim, which must be moved aside by its owner.
	id := pack.Manifest.ID
	if err := root.Mkdir(id, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s; keep it, or move an incomplete directory aside and restart", ErrDestinationExists, id)
		}
		return err
	}
	// Hard links publish complete files exclusively on the same filesystem.
	// No request can see a partially written manifest, even with two starters.
	for _, name := range names {
		if err := root.Link(stage+"/"+name, id+"/"+name); err != nil {
			return fmt.Errorf("publish %s: %w; move the incomplete %s directory aside and restart (storage must support hard links)", name, err, id)
		}
	}
	if err := root.Link(stage+"/manifest.pending", id+"/manifest.json"); err != nil {
		return fmt.Errorf("publish manifest: %w; move the incomplete %s directory aside and restart (storage must support hard links)", err, id)
	}
	return nil
}

func writeNew(root *os.Root, name string, data []byte) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	return errors.Join(writeErr, closeErr)
}
