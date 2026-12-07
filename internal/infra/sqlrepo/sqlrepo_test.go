package sqlrepo_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xplexer-lab/xplexer/internal/domain"
	"github.com/xplexer-lab/xplexer/internal/infra/sqlrepo"
	"github.com/xplexer-lab/xplexer/internal/usecases"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestTxManager_Do(t *testing.T) {
	txm, err := sqlrepo.NewTxManager(
		sqlite.Open(filepath.Join(t.TempDir(), "tx.db")),
		&gorm.Config{Logger: logger.Discard},
	)
	require.NoError(t, err)

	t.Run("rolls back writes made through the context repositories", func(t *testing.T) {
		project := domain.MustNewProject("rolled-back")
		failure := errors.New("failure after insert")

		_, err := txm.Do(t.Context(), func(ctx context.Context, _ usecases.Repositories) (any, error) {
			repos, err := usecases.Repos(ctx)
			require.NoError(t, err)
			require.NoError(t, repos.Projects.Insert(ctx, project))

			return nil, failure
		})
		require.ErrorIs(t, err, failure)

		_, err = txm.Repos().Projects.FindOne(t.Context(), project.Id())
		assert.Error(t, err)
	})

	t.Run("commits on success", func(t *testing.T) {
		project := domain.MustNewProject("committed")

		_, err := txm.Do(t.Context(), func(ctx context.Context, r usecases.Repositories) (any, error) {
			return nil, r.Projects.Insert(ctx, project)
		})
		require.NoError(t, err)

		_, err = txm.Repos().Projects.FindOne(t.Context(), project.Id())
		assert.NoError(t, err)
	})
}

func TestRepos_WithoutTxManager(t *testing.T) {
	_, err := usecases.Repos(t.Context())
	assert.Error(t, err)
}
