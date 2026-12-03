// Package app wires the configuration, the API client and the MCP server.
package app

import (
	"context"
	"fmt"
	"io"
	"runtime/debug"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/config"
	"github.com/maksflex/mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const serverName = "maksflex-mcp"

var version = ""

// IO holds the streams of the process.
type IO struct {
	Stdin  io.ReadCloser
	Stdout io.WriteCloser
	Stderr io.Writer
}

// Version returns the version of the build.
func Version() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// Run serves the MCP protocol on the streams and returns the exit code.
func Run(ctx context.Context, getenv func(string) string, streams IO) int {
	cfg, err := config.Load(getenv)
	if err != nil {
		_, _ = fmt.Fprintln(streams.Stderr, err.Error())
		return config.ExitCodeConfig
	}
	server := NewServer(newClient(cfg))
	transport := &mcp.IOTransport{Reader: streams.Stdin, Writer: streams.Stdout}
	if err := server.Run(ctx, transport); err != nil && ctx.Err() == nil {
		_, _ = fmt.Fprintln(streams.Stderr, "The server stopped:", err)
		return 1
	}
	return 0
}

// NewServer makes an MCP server with the three tools.
func NewServer(reader tools.Reader) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: Version()}, nil)
	tools.Register(server, reader)
	return server
}

func newClient(cfg config.Config) *client.Client {
	return client.New(client.Options{
		BaseURL:   cfg.APIURL,
		Token:     cfg.Token,
		UserAgent: serverName + "/" + Version(),
	})
}
