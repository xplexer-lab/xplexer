package gormrepo

import (
	"context"
	"errors"

	"github.com/xplexer-lab/xplexer/pkg/xkit/entity"
	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
	"github.com/xplexer-lab/xplexer/pkg/xkit/query"
	"gorm.io/gorm"
)

var (
	_ entity.Repository[entity.Aggregate[any], any] = new(Repository[entity.Aggregate[any], any, Model])
)

// Creates empty entity
type Factory[E any] func() E

// State <-> Model mapping and vice versa
type ToModelFn[S any, M any] func(S) (*M, error)
type ToStateFn[S any, M any] func(*M) (S, error)

type Repository[E entity.Aggregate[S], S any, M any] struct {
	db      *gorm.DB
	factory Factory[E]
	toModel ToModelFn[S, M]
	toState ToStateFn[S, M]
}

func New[E entity.Aggregate[S], S any, M any](
	db *gorm.DB,
	factory Factory[E],
	toModel ToModelFn[S, M],
	toState ToStateFn[S, M],
) *Repository[E, S, M] {
	return &Repository[E, S, M]{
		db:      db,
		factory: factory,
		toModel: toModel,
		toState: toState,
	}
}

func (r *Repository[E, S, M]) Insert(ctx context.Context, ent E) error {
	state := ent.ToState()
	model, err := r.toModel(state)

	if err != nil {
		return err
	}

	if validator, ok := any(ent).(interface{ Validate() error }); ok {
		if err := validator.Validate(); err != nil {
			return err
		}
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}

	state, err = r.toState(model)

	if err != nil {
		return err
	}

	// backward propagation
	return ent.Load(state)
}

func (r *Repository[E, S, M]) FindOne(ctx context.Context, id entity.Id) (E, error) {
	var model M
	var empty E

	if err := r.db.WithContext(ctx).First(&model, "id = ?", id.Hex()).Error; err != nil {
		return empty, wrapGormError(err)
	}

	state, err := r.toState(&model)
	if err != nil {
		return empty, err
	}

	ent := r.factory()
	if err := ent.Load(state); err != nil {
		return empty, err
	}

	return ent, nil
}

func (r *Repository[E, S, M]) Update(ctx context.Context, id entity.Id, update func(E) error) error {
	ent, err := r.FindOne(ctx, id)

	if err != nil {
		return err
	}

	if err := update(ent); err != nil {
		return err
	}

	return r.Save(ctx, ent)
}

func (r *Repository[E, S, M]) Delete(ctx context.Context, id entity.Id) error {
	var model M

	res := r.db.WithContext(ctx).
		Where("id = ?", id.Hex()).
		Delete(&model)

	if res.Error != nil {
		return wrapGormError(res.Error)
	}

	if res.RowsAffected == 0 {
		return entity.ErrNotFound
	}

	return nil
}

func (r *Repository[E, S, M]) Save(ctx context.Context, ent E) error {
	version := ent.Version()
	ent.SetVersion(version + 1)

	newModel, err := r.toModel(ent.ToState())

	if err != nil {
		return err
	}

	ent.SetVersion(version)

	result := r.db.WithContext(ctx).
		Model(newModel).
		Select("*"). // write zero values too
		Omit("id", "created_at").
		Where("id = ? AND __v = ?", ent.Id().Hex(), version).
		Updates(newModel)

	if result.Error != nil {
		return wrapGormError(result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrOptimisticLock
	}

	ent.SetVersion(version + 1)

	return nil
}

func (r *Repository[E, S, M]) Find(ctx context.Context, cond query.Condition) ([]E, error) {
	var models []M

	db := r.db.WithContext(ctx).Model(new(M))

	if err := db.Find(&models).Error; err != nil {
		return nil, wrapGormError(err)
	}

	items := make([]E, 0, len(models))

	for _, model := range models {
		m := model

		state, err := r.toState(&m)
		if err != nil {
			return nil, err
		}

		ent := r.factory()
		if err := ent.Load(state); err != nil {
			return nil, err
		}

		items = append(items, ent)
	}

	return items, nil
}

func wrapGormError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.ErrNotFound.Wrap(err)
	}

	return errpack.Wrap(err, "gorm error", errpack.Infra())
}
