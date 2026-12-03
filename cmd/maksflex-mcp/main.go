// Command maksflex-mcp is an MCP server for the read data of MaksFlex.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/maksflex/mcp/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := app.Run(ctx, os.Getenv, app.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr})
	stop()
	os.Exit(code)
}
