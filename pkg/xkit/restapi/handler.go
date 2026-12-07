package restapi

import (
	"net/http"
	"reflect"
)

type (
	Middleware = func(http.Handler) http.Handler

	Middlewares []Middleware

	Handler interface {
		http.Handler
		In() reflect.Type
		Out() reflect.Type
		Middlewares() Middlewares
	}

	handlerCfg struct {
		middlewares       Middlewares
		errorCodeFallback int
		successCode       int
	}

	HandlerOpt func(*handlerCfg)
)

func WithErrorStatusCode(
	code int,
) HandlerOpt {
	return func(hc *handlerCfg) {
		hc.errorCodeFallback = code
	}
}

func WithSuccessCode(code int) OperationOpt {
	return func(oh *operationHanlder) {
		oh.successCode = code
	}
}

func (hc handlerCfg) getSuccessCode() int {
	if hc.successCode > 0 {
		return hc.successCode
	}

	return http.StatusOK
}

func (hc handlerCfg) getErrorCodeFallback() int {
	if hc.errorCodeFallback > 0 {
		return hc.errorCodeFallback
	}

	return http.StatusInternalServerError
}
