package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	input := flag.String("source", "", "unchanged Joey, Daniel or Vicki ZIP")
	output := flag.String("output", "", "destination directory for the embedded JSON mapping")
	flag.Parse()
	if *input == "" || *output == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := prepare(*input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func prepare(input, output string) error {
	f, err := os.Open(input)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxArchiveBytes+1))
	if err != nil {
		return err
	}
	profile, err := recognize(data)
	if err != nil {
		return err
	}
	pack, err := convert(data, profile)
	if err != nil {
		return err
	}
	if err := writeMapping(pack, output); err != nil {
		return err
	}
	fmt.Printf("%s.json: %d cues\n", pack.Directory, len(pack.Manifest.Cues))
	for _, cue := range pack.Skipped {
		fmt.Printf("SILENT %s: missing recording\n", cue)
	}
	return nil
}

func writeMapping(pack Pack, output string) error {
	data, err := json.Marshal(pack.Manifest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0700); err != nil {
		return err
	}
	name := filepath.Join(output, pack.Directory+".json")
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return errors.Join(err, f.Close())
}
