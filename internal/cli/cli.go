package cli

import (
	"log/slog"
	"os"

	"github.com/alecthomas/kingpin"
	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
)

type logLevel string

const (
	logLevelDebug logLevel = "debug"
	logLevelInfo  logLevel = "info"
	logLevelWarn  logLevel = "warn"
	logLevelError logLevel = "error"
)

const (
	helpRoot = `
	TODO: add some base help
	`
)

func New(name string) *Cli {

	cmd := Cli{
		root: kingpin.New(name, helpRoot),
	}
	cmd.logger = cmd.buildLogger()

	cmd.root.Flag("log-level", "Set logging level").Default("debug").EnumVar(&cmd.logLevel, "debug", "info", "warn", "error")
	cmd.root.PreAction(func(_ *kingpin.ParseContext) error {
		// Rebuild logger because of severity level depends on flag
		cmd.logger = cmd.buildLogger()
		return nil
	})

	cmd.workerCommand()
	cmd.controlPlaneCommand()
	cmd.controlPlaneUiCommand()
	cmd.configCommand()

	return &cmd
}

type Cli struct {
	root     *kingpin.Application
	logger   *slog.Logger
	logLevel string
}

// Run parses args and executes the selected command. The error is already
// logged; the caller only has to set the exit code.
func (c *Cli) Run(args []string) error {
	command, err := c.root.Parse(args)
	if err != nil {
		c.logger.Error("failed to execute", slog.Any("err", err))
		return err
	}

	c.logger.Debug("executed", slog.String("command", command))

	return nil
}

func (c *Cli) workerCommand() {
	worker := c.root.Command("worker", "run worker")

	worker.Action(func(pc *kingpin.ParseContext) error {
		return errpack.New("not implemented", errpack.Bootstrap())
	})
}

func (c *Cli) getLoggerLevel() slog.Level {
	switch logLevel(c.logLevel) {
	case logLevelError:
		return slog.LevelError
	case logLevelWarn:
		return slog.LevelWarn
	case logLevelInfo:
		return slog.LevelInfo
	case logLevelDebug:
		fallthrough
	default:
		return slog.LevelDebug
	}
}

func (c *Cli) buildLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: c.getLoggerLevel(),
	}))
}

func (c *Cli) controlPlaneUiCommand() {
	cp := c.root.Command("control-plane-ui", "contol plane ui interface")
	cp.Action(func(pc *kingpin.ParseContext) error {
		return errpack.New("non implemented", errpack.Bootstrap())
	})
}

func (c *Cli) configCommand() {
	cp := c.root.Command("config", "config related actions")

	validate := cp.Command("validate", "validate config")
	validate.Arg("path", "path to condif file to validate").Required().String()
	validate.Action(func(pc *kingpin.ParseContext) error {
		return errpack.New("non implemented", errpack.Bootstrap())
	})

	cp.
		Command("gen", "generate example file name").
		Action(func(pc *kingpin.ParseContext) error {
			return errpack.New("not implemented", errpack.Bootstrap())
		})
}
