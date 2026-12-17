package callerimport

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Report struct {
	Input, ID, Message string
	Installed          bool
	Silent             []string
	AudioBytes, Files  int
}

// Prepare processes immediate ZIPs once, offline and sequentially. Only a
// configured-root error is fatal. Individual input failures are reported.
func Prepare(directory string, report func(Report)) error {
	return prepare(directory, Starters(), report)
}

func prepare(directory string, profiles []Starter, report func(Report)) error {
	if directory == "" {
		return nil
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return fmt.Errorf("open caller directory: %w", err)
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return err
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	for _, entry := range entries {
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".zip") {
			continue
		}
		result := prepareOne(root, entry.Name(), profiles)
		if report != nil {
			report(result)
		}
	}
	return nil
}

func prepareOne(root *os.Root, name string, profiles []Starter) Report {
	result := Report{Input: name}
	data, err := readSource(root, name)
	if err != nil {
		result.Message = fmt.Sprintf("not prepared: %v; copy a complete regular ZIP (not a link) and restart", err)
		return result
	}
	profile, err := recognize(data, profiles)
	if err != nil {
		result.Message = err.Error() + "; use a supported download from Sounds & animations and restart"
		return result
	}
	result.ID = profile.ID
	if _, err := root.Lstat(profile.ID); err == nil {
		result.Message = "kept existing destination; if it is incomplete or linked, move it aside and restart; if another writer is preparing it, restart after that writer finishes"
		return result
	} else if !errors.Is(err, os.ErrNotExist) {
		result.Message = fmt.Sprintf("cannot inspect destination: %v; check caller-folder permissions and restart", err)
		return result
	}
	pack, err := convert(data, profile)
	if err == nil {
		err = install(pack, root)
	}
	if err != nil {
		result.Message = fmt.Sprintf("not prepared: %v; check the supported ZIP and writable caller storage, then restart", err)
		return result
	}
	result.Installed = true
	result.Silent = pack.Skipped
	result.Files = len(pack.Audio)
	for _, audio := range pack.Audio {
		result.AudioBytes += len(audio)
	}
	result.Message = fmt.Sprintf("prepared %s: %d audio bytes in %d files", profile.Name, result.AudioBytes, result.Files)
	return result
}

func readSource(root *os.Root, name string) ([]byte, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() || before.Size() > MaxArchiveBytes {
		return nil, fmt.Errorf("not a regular ZIP within %d bytes", MaxArchiveBytes)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(before, opened) || !opened.Mode().IsRegular() {
		return nil, fmt.Errorf("source changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxArchiveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxArchiveBytes {
		return nil, fmt.Errorf("source exceeds compressed limit")
	}
	return data, nil
}
