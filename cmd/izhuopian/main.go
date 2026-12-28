package main

import (
	"os"

	"github.com/imlewc/izhuopian-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:]))
}
