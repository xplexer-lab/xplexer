package config

import (
	"errors"
	"io"
	"os"

	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
	"gopkg.in/yaml.v3"
)

const (
	DriverSqlite   = "sqlite"
	DriverPostgres = "postgres"

	defaultListen    = ":8080"
	defaultSqliteDSN = "xplexer.db"
)

// ControlPlane config struct
type ControlPlane struct {
	// Listen is the HTTP listen address, host:port.
	Listen   string   `yaml:"listen"`
	Database Database `yaml:"database"`
}

type Database struct {
	// Driver is either sqlite or postgres.
	Driver string `yaml:"driver"`
	// DSN is a file path for sqlite and a connection string for postgres.
	DSN string `yaml:"dsn"`
}

// LoadControlPlane reads the YAML file at path. An empty path gives an empty
// config. Call Complete once all overrides are applied.
func LoadControlPlane(path string) (ControlPlane, error) {
	var cfg ControlPlane

	if path == "" {
		return cfg, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return cfg, errpack.Wrap(err, "failed to open config", errpack.Bootstrap())
	}
	defer func() { _ = file.Close() }()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return cfg, errpack.Wrap(err, "failed to parse config", errpack.Bootstrap())
	}

	return cfg, nil
}

// Complete fills in defaults and validates the result.
func (c *ControlPlane) Complete() error {
	if c.Listen == "" {
		c.Listen = defaultListen
	}

	if c.Database.Driver == "" {
		c.Database.Driver = DriverSqlite
	}

	switch c.Database.Driver {
	case DriverSqlite:
		if c.Database.DSN == "" {
			c.Database.DSN = defaultSqliteDSN
		}
	case DriverPostgres:
		if c.Database.DSN == "" {
			return errpack.New("database dsn is required for postgres", errpack.Bootstrap())
		}
	default:
		return errpack.New("unsupported database driver: "+c.Database.Driver, errpack.Bootstrap())
	}

	return nil
}
