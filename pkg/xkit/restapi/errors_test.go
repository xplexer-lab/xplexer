package restapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/stretchr/testify/require"
	"github.com/xplexer-lab/xplexer/pkg/xkit/entity"
	"github.com/xplexer-lab/xplexer/pkg/xkit/errpack"
	"github.com/xplexer-lab/xplexer/pkg/xkit/logger"
	"github.com/xplexer-lab/xplexer/pkg/xkit/restapi"
)

func TestRouter_Errors(t *testing.T) {
	type in struct{}

	failWith := func(err error) restapi.Handler {
		return restapi.Operation(restapi.WithHandler(func(context.Context, in) (any, error) {
			return nil, err
		}))
	}

	cause := errors.New("secret cause")

	testCases := []struct {
		name    string
		handler restapi.Handler
		status  int
		message string
	}{
		{"not-found", failWith(entity.ErrNotFound.Wrap(cause)), http.StatusNotFound, "entity not found"},
		{"conflict", failWith(entity.ErrOptimisticLock), http.StatusConflict, "err optimistic lock"},
		{"bad-request", failWith(errpack.New("nope", errpack.BadRequest(), errpack.WithPrev(cause))), http.StatusBadRequest, "nope"},
		{"domain", failWith(errpack.New("rule", errpack.Domain(), errpack.WithPrev(cause))), http.StatusUnprocessableEntity, "rule"},
		{"infra", failWith(errpack.Wrap(cause, "db", errpack.Infra())), http.StatusInternalServerError, "Internal Server Error"},
		{"panic", restapi.Operation(restapi.WithHandler(func(context.Context, in) (any, error) {
			panic("boom")
		})), http.StatusInternalServerError, "Internal Server Error"},
	}

	router := restapi.NewRouter()
	router.SetLogger(logger.NewDummy())
	for _, tt := range testCases {
		router.Get("/"+tt.name, tt.handler)
	}

	handler, err := router.BuildHandler()
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			httpexpect.Default(t, server.URL).
				GET("/" + tt.name).
				Expect().
				Status(tt.status).
				JSON().Object().HasValue("error", tt.message)
		})
	}
}
