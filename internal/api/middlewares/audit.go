package middlewares

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const auditLoggerName = "go-model.audit.http"

type responseRecorder struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func AuditLogging(next http.Handler, logger *slog.Logger, excludedPaths ...string) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, path := range excludedPaths {
			if strings.HasPrefix(r.URL.Path, path) {
				next.ServeHTTP(w, r)

				return
			}
		}

		recorder := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		start := time.Now()
		defer func() {
			recovered := recover()
			errorType, errorMessage := "", ""
			if recovered != nil {
				errorType = fmt.Sprintf("%T", recovered)
				errorMessage = fmt.Sprint(recovered)
				if !recorder.wroteHeader {
					recorder.statusCode = http.StatusInternalServerError
				}
			}
			logAuditRequest(logger, r, recorder.statusCode, time.Since(start), errorType, errorMessage)
			if recovered != nil {
				panic(recovered)
			}
		}()

		next.ServeHTTP(recorder, r)
	})
}

func NewAuditLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return attr
			}
			switch attr.Key {
			case slog.TimeKey:
				attr.Key = "@timestamp"
				attr.Value = slog.StringValue(attr.Value.Time().UTC().Format(time.RFC3339Nano))
			case slog.LevelKey:
				attr.Key = "log.level"
			case slog.MessageKey:
				attr.Key = "message"
			}

			return attr
		},
	}))
}

func (w *responseRecorder) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.statusCode = statusCode
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *responseRecorder) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}

	return w.ResponseWriter.Write(body)
}

func (w *responseRecorder) Flush() {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *responseRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *responseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("response writer does not support hijacking")
	}

	return hijacker.Hijack()
}

func logAuditRequest(logger *slog.Logger, r *http.Request, status int, duration time.Duration, errorType, errorMessage string) {
	attributes := []slog.Attr{
		slog.String("log.logger", auditLoggerName),
		slog.String("event.kind", "event"),
		slog.Any("event.category", []string{"web"}),
		slog.String("event.dataset", "go-model.audit.http"),
		slog.String("event.outcome", outcome(status)),
		slog.String("ecs.version", "8.11.0"),
		slog.String("http.request.method", r.Method),
		slog.Int("http.response.status_code", status),
		slog.String("url.path", r.URL.Path),
		slog.Int64("duration_ms", duration.Milliseconds()),
	}

	if id := CorrelationIDFromContext(r.Context()); id != "" {
		attributes = append(attributes, slog.String("http.request.id", id))
	}
	if r.URL.RawQuery != "" {
		attributes = append(attributes, slog.String("url.query", r.URL.RawQuery))
	}
	if userID := subjectFromAuthorization(r.Header.Get("Authorization")); userID != "" {
		attributes = append(attributes, slog.String("user.id", userID))
	}
	if userAgent := r.UserAgent(); userAgent != "" {
		attributes = append(attributes, slog.String("user_agent.original", userAgent))
	}
	if clientAddress, clientPort, ok := clientDetails(r); ok {
		attributes = append(attributes,
			slog.String("client.address", clientAddress),
			slog.Int("client.port", clientPort),
		)
	}
	if errorType != "" {
		attributes = append(attributes,
			slog.String("error.type", errorType),
			slog.String("error.message", errorMessage),
		)
	}

	logger.LogAttrs(r.Context(), slog.LevelInfo, fmt.Sprintf("%s %s %d", r.Method, r.URL.Path, status), attributes...)
}

func outcome(status int) string {
	if status >= http.StatusBadRequest {
		return "failure"
	}

	return "success"
}

func clientDetails(r *http.Request) (string, int, bool) {
	host, portString, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	address := host
	if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
		address = strings.TrimSpace(strings.Split(forwardedFor, ",")[0])
	}
	if address == "" || err != nil {
		return address, 0, address != ""
	}
	port, err := strconv.Atoi(portString)
	if err != nil {
		return address, 0, true
	}

	return address, port, true
}

func subjectFromAuthorization(header string) string {
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Subject string `json:"sub"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}

	return claims.Subject
}
