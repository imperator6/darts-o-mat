// Command migrations runs Ant's developer tools against the server's models.
package main

import (
	"fmt"
	"os"

	"github.com/sj14/darts-o-mat/internal/server/store"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./internal/server/store/cmd/migrations <sqlite|postgres> <ant command> [args]")
		os.Exit(2)
	}
	engine := os.Args[1]
	if engine != "sqlite" && engine != "postgres" {
		fmt.Fprintf(os.Stderr, "Unknown database dialect %q\n", engine)
		os.Exit(2)
	}
	// Ant's Main reads commands after argv[0].
	os.Args = os.Args[1:]
	store.MigrationCLI(engine)
}
