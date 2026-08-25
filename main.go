package main

import (
	"os"

	"stefan-fr/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
