// Command agent-links links shared instructions and portable Agent Skills into
// supported AI coding harnesses.
package main

import (
	"os"

	"github.com/johnnymayodev/agents/agent-links/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
