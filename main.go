package main

import (
	"fmt"
	"os"

	"github.com/jarlex/gommander/command"
	"github.com/jarlex/gommander/gerrors"
)

func main() {
	if err := command.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(gerrors.ExitCode(err))
	}
}
