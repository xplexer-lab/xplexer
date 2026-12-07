package sqlrepo

import (
	"context"
	"database/sql"

	"github.com/xplexer-lab/xplexer/internal/config"
	"github.com/xplexer-lab/xplexer/internal/usecases"
	"github.com/xplexer-lab/xplexer/pkg/xkit/consistency"
	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open creates a TxManager for the configured database.
func Open(db config.Database, cfg *gorm.Config) (usecases.TxManager, error) {
	switch db.Driver {
	case config.DriverSqlite:
		return NewTxManager(sqlite.Open(db.DSN), cfg)
	case config.DriverPostgres:
		return NewTxManager(postgres.Open(db.DSN), cfg)
	default:
		return nil, errpack.New("unsupported database driver: "+db.Driver, errpack.Bootstrap())
	}
}

func NewTxManager(dialector gorm.Dialector, cfg *gorm.Config) (usecases.TxManager, error) {
	db, err := gorm.Open(dialector, cfg)

	if err != nil {
		return nil, errpack.Wrap(err, "failed to create gorm connection", errpack.Bootstrap())
	}

	if err := db.AutoMigrate(&projectModel{}); err != nil {
		return nil, errpack.Wrap(err, "failed to migrate", errpack.Bootstrap())
	}

	return &txManager{
		db: db,
	}, nil
}

var (
	_ usecases.TxManager = new(txManager)
)

type txManager struct {
	db *gorm.DB
}

func (tx *txManager) Do(
	ctx context.Context,
	handle func(context.Context, usecases.Repositories) (any, error),
	_ ...consistency.TxOpt,
) (any, error) {
	var res any

	err := tx.db.
		WithContext(ctx).
		Transaction(
			func(tx *gorm.DB) error {
				var err error
				repos := newReposiotries(tx)
				res, err = handle(consistency.WithRepos(ctx, repos), repos)
				return err
			},
			&sql.TxOptions{Isolation: sql.LevelDefault}, // todo: add possibility to change isolation level
		)

	return res, err
}

// Close closes the underlying connection pool.
func (tx *txManager) Close() error {
	db, err := tx.db.DB()
	if err != nil {
		return errpack.Wrap(err, "failed to get connection pool", errpack.Infra())
	}

	return errpack.Wrap(db.Close(), "failed to close connection pool", errpack.Infra())
}

func (tx *txManager) Repos() usecases.Repositories {
	return newReposiotries(tx.db)
}

func newReposiotries(tx *gorm.DB) usecases.Repositories {
	return usecases.Repositories{
		Projects: newProjectRepository(tx),
	}
}
