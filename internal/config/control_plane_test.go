package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xplexer-lab/xplexer/internal/config"
)

func TestControlPlane(t *testing.T) {
	write := func(t *testing.T, content string) string {
		path := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}

	t.Run("defaults to sqlite", func(t *testing.T) {
		cfg, err := config.LoadControlPlane("")
		require.NoError(t, err)
		require.NoError(t, cfg.Complete())

		assert.Equal(t, ":8080", cfg.Listen)
		assert.Equal(t, config.Database{Driver: config.DriverSqlite, DSN: "xplexer.db"}, cfg.Database)
	})

	t.Run("reads file", func(t *testing.T) {
		cfg, err := config.LoadControlPlane(write(t, "listen: 127.0.0.1:9000\ndatabase:\n  driver: postgres\n  dsn: host=db\n"))
		require.NoError(t, err)
		require.NoError(t, cfg.Complete())

		assert.Equal(t, "127.0.0.1:9000", cfg.Listen)
		assert.Equal(t, config.Database{Driver: config.DriverPostgres, DSN: "host=db"}, cfg.Database)
	})

	t.Run("accepts empty file", func(t *testing.T) {
		_, err := config.LoadControlPlane(write(t, ""))
		assert.NoError(t, err)
	})

	t.Run("rejects missing file and unknown fields", func(t *testing.T) {
		_, err := config.LoadControlPlane(filepath.Join(t.TempDir(), "absent.yaml"))
		assert.Error(t, err)

		_, err = config.LoadControlPlane(write(t, "lissten: :1\n"))
		assert.Error(t, err)
	})

	t.Run("rejects invalid database", func(t *testing.T) {
		for _, db := range []config.Database{{Driver: "mysql"}, {Driver: config.DriverPostgres}} {
			cfg := config.ControlPlane{Database: db}
			assert.Error(t, cfg.Complete())
		}
	})
}
