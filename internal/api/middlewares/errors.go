package middlewares

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
)

func ErrorHandling(next http.Handler, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			logger.Error(
				fmt.Sprintf("Unhandled exception on %s %s", r.Method, r.URL.Path),
				slog.String("error.type", fmt.Sprintf("%T", recovered)),
				slog.String("error.message", fmt.Sprint(recovered)),
				slog.String("error.stack_trace", string(debug.Stack())),
			)
			if recorder.wroteHeader {
				return
			}

			recorder.Header().Set("Content-Type", "application/problem+json")
			recorder.WriteHeader(http.StatusInternalServerError)
			if err := json.NewEncoder(recorder).Encode(models.ProblemResponse{
				Type:     "about:blank",
				Title:    "An unexpected error occurred.",
				Status:   http.StatusInternalServerError,
				Instance: r.URL.Path,
			}); err != nil {
				logger.Error("write unhandled error response", slog.String("error", err.Error()))
			}
		}()

		next.ServeHTTP(recorder, r)
	})
}
