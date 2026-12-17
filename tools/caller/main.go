// caller explicitly prepares private starter recordings. It is not part of either
// application's build or startup and never downloads anything without -download.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/frontend/presentation/callerimport"
)

func main() {
	voice := flag.String("voice", "", "starter voice: joey, daniel or vicki")
	source := flag.String("source", "", "local source ZIP (required)")
	output := flag.String("output", "", "local caller directory (required; existing packs are never replaced)")
	download := flag.Bool("download", false, "explicitly download the pinned source to a new -source file")
	flag.Parse()
	if err := run(*voice, *source, *output, *download); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(voice, source, output string, download bool) error {
	profile, ok := callerimport.StarterByID(voice)
	if !ok || source == "" || output == "" {
		return fmt.Errorf("specify -voice joey|daniel|vicki, -source and -output")
	}
	if download {
		if err := downloadSource(profile, source); err != nil {
			return err
		}
	}
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, callerimport.MaxArchiveBytes+1))
	if err != nil {
		return err
	}
	if len(data) > callerimport.MaxArchiveBytes {
		return fmt.Errorf("source exceeds %d bytes", callerimport.MaxArchiveBytes)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != profile.SHA256 {
		return fmt.Errorf("source checksum does not match pinned %s archive", voice)
	}
	pack, err := callerimport.Convert(data)
	if err != nil {
		return err
	}
	if err := callerimport.Install(pack, output); err != nil {
		return err
	}
	var bytes int
	for _, audio := range pack.Audio {
		bytes += len(audio)
	}
	fmt.Printf("%s: source %d bytes; installed audio %d bytes in %d files\n", profile.Name, len(data), bytes, len(pack.Audio))
	for _, cue := range pack.Skipped {
		fmt.Printf("SILENT %s: the source has no phrase\n", cue)
	}
	return nil
}

func downloadSource(profile callerimport.Starter, destination string) error {
	// Exclusive creation prevents accidentally replacing recordings or local work.
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		file.Close()
		if !complete {
			os.Remove(destination)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, profile.URL, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", response.Status)
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(response.Body, callerimport.MaxArchiveBytes+1))
	if err != nil {
		return err
	}
	if n > callerimport.MaxArchiveBytes || hex.EncodeToString(hash.Sum(nil)) != profile.SHA256 {
		return fmt.Errorf("download size/checksum does not match pinned source")
	}
	if err := file.Close(); err != nil {
		return err
	}
	complete = true
	return nil
}
