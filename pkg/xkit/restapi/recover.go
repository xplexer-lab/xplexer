package restapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/go-chi/chi/v5/middleware"
)

// recoverer turns a panic in a handler or middleware into a 500 response.
func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		defer func() {
			rec := recover()
			if rec == nil {
				return
			}

			// net/http uses it to abort a response, so it must not be swallowed
			if rec == http.ErrAbortHandler {
				panic(rec)
			}

			ctx := r.Context()
			log := logger(ctx)
			log.ErrorContext(ctx, "request panicked",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Any("panic", rec),
				slog.String("stack", string(debug.Stack())),
			)

			// too late to change the status if the response has already started
			if ww.Status() != 0 {
				return
			}

			ww.Header().Set("Content-Type", "application/json")
			ww.WriteHeader(http.StatusInternalServerError)

			if err := json.NewEncoder(ww).Encode(ErrorResponse{Error: "Internal Server Error"}); err != nil {
				log.ErrorContext(ctx, "failed to write error response", slog.Any("err", err))
			}
		}()

		next.ServeHTTP(ww, r)
	})
}
