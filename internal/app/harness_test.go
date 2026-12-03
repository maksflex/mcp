package app_test

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"

	"github.com/maksflex/mcp/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const fakeToken = "mfx_at_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type teeCloser struct {
	io.WriteCloser
	tee io.Writer
}

func (t teeCloser) Write(p []byte) (int, error) {
	_, _ = t.tee.Write(p)
	return t.WriteCloser.Write(p)
}

func getenv(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

type running struct {
	session *mcp.ClientSession
	stdout  *syncBuffer
	stderr  *syncBuffer
	code    chan int
}

func start(t *testing.T, env map[string]string) *running {
	t.Helper()
	toServerR, toServerW := io.Pipe()
	fromServerR, fromServerW := io.Pipe()
	r := &running{stdout: &syncBuffer{}, stderr: &syncBuffer{}, code: make(chan int, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	streams := app.IO{Stdin: toServerR, Stdout: teeCloser{fromServerW, r.stdout}, Stderr: r.stderr}
	go func() { r.code <- app.Run(ctx, getenv(env), streams) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: fromServerR, Writer: toServerW}, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	r.session = session
	t.Cleanup(func() {
		_ = session.Close()
		cancel()
	})
	return r
}

func exitCode(t *testing.T, env map[string]string) (int, string) {
	t.Helper()
	stderr := &syncBuffer{}
	streams := app.IO{Stdin: io.NopCloser(bytes.NewReader(nil)), Stdout: nopWriteCloser{io.Discard}, Stderr: stderr}
	return app.Run(context.Background(), getenv(env), streams), stderr.String()
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
