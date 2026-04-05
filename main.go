package main

import (
	"os"

	"github.com/nazzzus/autosuche/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
