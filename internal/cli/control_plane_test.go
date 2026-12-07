package cli

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCli_Run_ReturnsError(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent.yaml")

	testCases := map[string]struct {
		args    []string
		message string
	}{
		"not implemented command": {[]string{"worker"}, "not implemented"},
		"config validate":         {[]string{"config", "validate", absent}, "non implemented"},
		"missing config":          {[]string{"control-plane", "--config", absent}, "failed to open config"},
		"unknown driver":          {[]string{"control-plane", "--db-driver", "mysql"}, "unsupported database driver"},
		"unknown flag":            {[]string{"control-plane", "--nope"}, "unknown long flag"},
	}

	for name, tt := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.ErrorContains(t, New("xplexer").Run(tt.args), tt.message)
		})
	}
}

func TestControlPlaneFlags_Resolve(t *testing.T) {
	cfg, err := controlPlaneFlags{port: 9000}.resolve()
	require.NoError(t, err)
	assert.Equal(t, ":9000", cfg.Listen)

	cfg, err = controlPlaneFlags{host: "127.0.0.1"}.resolve()
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1:8080", cfg.Listen)
}

func TestCli_Serve_ShutsDownGracefully(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})

	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- New("xplexer").serve(ctx, listener, handler) }()

	status := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		_ = res.Body.Close()
		status <- res.StatusCode
	}()

	<-started
	cancel()

	// shutdown has to wait for the in-flight request
	select {
	case err := <-served:
		t.Fatalf("server stopped with a request in flight: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(release)

	assert.NoError(t, <-served)
	assert.Equal(t, http.StatusNoContent, <-status)
}
