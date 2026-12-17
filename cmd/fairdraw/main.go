package main

import (
	"os"

	"github.com/snadrus/fairdraw/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
