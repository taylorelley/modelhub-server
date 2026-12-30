package main

import (
	"context"
	"os"

	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd"
)

func main() {
	command := cmd.RootCmd
	if err := command.ExecuteContext(context.Background()); err != nil {
		os.Exit(1)
	}
}
