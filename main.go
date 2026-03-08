package main

import (
	"os"

	"github.com/RytTnk/agentctl/cmd/agentctl"
)

func main() {
	if err := agentctl.Execute(); err != nil {
		os.Exit(1)
	}
}
