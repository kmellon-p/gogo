// Command gogo runs Token Grand Prix in an interactive terminal.
package main

import (
	"fmt"
	"os"

	"github.com/kmellon-p/gogo/internal/game"
)

func main() {
	if err := game.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
