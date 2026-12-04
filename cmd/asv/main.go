package main

import (
	"fmt"
	"os"

	"github.com/damonleelcx/agent-session-vault/internal/cli"
)

func main() {
	err := cli.Run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	if err == nil {
		return
	}
	if err.Error() != "usage" {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(2)
}
