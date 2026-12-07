package consistency

//go:generate go tool go-enum -f=$GOFILE --output-suffix=_enum_gen

import (
	"context"
	"net/http"

	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
)

type txManagerKey[T any] struct{}

// Isolation
// ENUM(ReadUncommited, ReadCommited, RepeatableRead, Serializable)
type Isolation string

// Strategy
// ENUM(OptimisticLocking, PessimisticLocking)
type Strategy int

func Tx[Out, Repos any](
	ctx context.Context,
	handler func(context.Context, Repos) (Out, error),
	opts ...TxOpt,
) (Out, error) {
	var empty Out

	val := ctx.Value(txManagerKey[Repos]{})
	if val == nil {
		return empty, errpack.New(
			"TxManager missing in context: did you forget Inject middleware for this module?",
			errpack.Unreachable(),
		)
	}

	mgr, ok := val.(TxManager[Repos])
	if !ok {
		return empty, errpack.New(
			"TxManager type mismatch in context",
			errpack.Unreachable(),
		)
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

	return resAny.(Out), nil
}

func Repos[Repos any](ctx context.Context) Repos {
	return ctx.Value(txManagerKey[Repos]{}).(TxManager[Repos]).Repos()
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
