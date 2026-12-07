package main

import (
	"os"

	"github.com/xplexer-lab/xplexer/internal/cli"
)

func main() {
	if err := cli.New(os.Args[0]).Run(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
