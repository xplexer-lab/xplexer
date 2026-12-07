package consistency

//go:generate go tool go-enum -f=$GOFILE --output-suffix=_enum_gen

import (
	"context"
	"net/http"

	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
)

type txManagerKey[T any] struct{}

type txReposKey[T any] struct{}

// Isolation
// ENUM(ReadUncommited, ReadCommited, RepeatableRead, Serializable)
type Isolation string

// Strategy
// ENUM(OptimisticLocking, PessimisticLocking)
type Strategy int

// Tx runs handler inside a transaction of the TxManager found in ctx.
func Tx[Out, Repos any](
	ctx context.Context,
	handler func(context.Context, Repos) (Out, error),
	opts ...TxOpt,
) (Out, error) {
	var empty Out

	mgr, err := manager[Repos](ctx)
	if err != nil {
		return empty, err
	}

	resAny, err := mgr.Do(
		ctx,
		func(txCtx context.Context, repos Repos) (any, error) {
			return handler(txCtx, repos)
		},
		opts...,
	)

	if err != nil {
		return empty, err
	}

	// the assertion fails only for a nil interface result, which is the zero value
	res, _ := resAny.(Out)

	return res, nil
}

// Repos returns the repositories bound to the transaction carried by ctx, or
// non-transactional ones outside a transaction.
func Repos[Repos any](ctx context.Context) (Repos, error) {
	if repos, ok := ctx.Value(txReposKey[Repos]{}).(Repos); ok {
		return repos, nil
	}

	mgr, err := manager[Repos](ctx)
	if err != nil {
		var empty Repos
		return empty, err
	}

	return mgr.Repos(), nil
}

// WithRepos binds transactional repositories to ctx. TxManager implementations
// use it for the context they pass to the transaction handler.
func WithRepos[Repos any](ctx context.Context, repos Repos) context.Context {
	return context.WithValue(ctx, txReposKey[Repos]{}, repos)
}

func manager[Repos any](ctx context.Context) (TxManager[Repos], error) {
	mgr, ok := ctx.Value(txManagerKey[Repos]{}).(TxManager[Repos])
	if !ok {
		return nil, errpack.New(
			"TxManager missing in context: did you forget Inject middleware for this module?",
			errpack.Unreachable(),
		)
	}

	return mgr, nil
}

func Inject[Repos any](
	mgr TxManager[Repos],
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), txManagerKey[Repos]{}, mgr))
			next.ServeHTTP(w, r)
		})
	}
}

type TxCfg struct{}

type TxOpt func(*TxCfg)

type TxManager[Repos any] interface {
	Do(context.Context, func(context.Context, Repos) (any, error), ...TxOpt) (any, error)
	Repos() Repos
}
