package main

import (
	"fmt"
	"os"

	"github.com/wingoxa/gitlab-helper/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
