package cli

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/alecthomas/kingpin"
	"github.com/xplexer-lab/xplexer/internal/config"
	"github.com/xplexer-lab/xplexer/internal/infra/sqlrepo"
	"github.com/xplexer-lab/xplexer/internal/usecases"
	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 15 * time.Second
	slowQuery         = 200 * time.Millisecond
)

type controlPlaneFlags struct {
	config   string
	host     string
	port     uint16
	dbDriver string
	dbDSN    string
}

func (c *Cli) controlPlaneCommand() {
	var flags controlPlaneFlags

	cmd := c.root.Command("control-plane", "contol plane")
	cmd.Flag("config", "Path to YAML configuration file").Short('c').StringVar(&flags.config)
	cmd.Flag("port", "Listen port, overrides config").Short('p').Uint16Var(&flags.port)
	cmd.Flag("host", "Listen host, overrides config").Short('h').StringVar(&flags.host)
	cmd.Flag("db-driver", "Database driver (sqlite, postgres), overrides config").StringVar(&flags.dbDriver)
	cmd.Flag("db-dsn", "Database DSN, overrides config").StringVar(&flags.dbDSN)

	cmd.Action(func(_ *kingpin.ParseContext) error {
		cfg, err := flags.resolve()
		if err != nil {
			return err
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		// restore default signal handling, so a second signal kills the process
		context.AfterFunc(ctx, stop)

		return c.runControlPlane(ctx, cfg)
	})
}

// resolve merges the config file with the flags; flags win.
func (f controlPlaneFlags) resolve() (config.ControlPlane, error) {
	cfg, err := config.LoadControlPlane(f.config)
	if err != nil {
		return cfg, err
	}

	if f.dbDriver != "" {
		cfg.Database.Driver = f.dbDriver
	}

	if f.dbDSN != "" {
		cfg.Database.DSN = f.dbDSN
	}

	if err := cfg.Complete(); err != nil {
		return cfg, err
	}

	if f.host == "" && f.port == 0 {
		return cfg, nil
	}

	host, port, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return cfg, errpack.Wrap(err, "invalid listen address", errpack.Bootstrap())
	}

	if f.host != "" {
		host = f.host
	}

	if f.port != 0 {
		port = strconv.Itoa(int(f.port))
	}

	cfg.Listen = net.JoinHostPort(host, port)

	return cfg, nil
}

// runControlPlane serves the control plane API until ctx is cancelled.
func (c *Cli) runControlPlane(ctx context.Context, cfg config.ControlPlane) error {
	txm, err := sqlrepo.Open(cfg.Database, &gorm.Config{
		// ParameterizedQueries keeps stored values out of the logs
		Logger: gormlogger.NewSlogLogger(c.logger, gormlogger.Config{
			LogLevel:                  gormlogger.Warn,
			SlowThreshold:             slowQuery,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
		}),
	})
	if err != nil {
		return err
	}

	if closer, ok := txm.(io.Closer); ok {
		defer func() {
			if err := closer.Close(); err != nil {
				c.logger.Error("failed to close database", slog.Any("err", err))
			}
		}()
	}

	handler, err := usecases.BuildRouter(txm, c.logger).BuildHandler()
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return errpack.Wrap(err, "failed to listen", errpack.Bootstrap())
	}

	c.logger.Info("server started",
		slog.String("listen", listener.Addr().String()),
		slog.String("db_driver", cfg.Database.Driver),
	)

	return c.serve(ctx, listener, handler)
}

// serve runs handler on listener and shuts down gracefully once ctx is done.
func (c *Cli) serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ErrorLog:          slog.NewLogLogger(c.logger.Handler(), slog.LevelError),
	}

	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return errpack.Wrap(err, "server failed", errpack.Infra())
	case <-ctx.Done():
	}

	c.logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return errpack.Wrap(err, "failed to shut down", errpack.Infra())
	}

	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return errpack.Wrap(err, "server failed", errpack.Infra())
	}

	return nil
}
