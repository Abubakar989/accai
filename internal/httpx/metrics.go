package httpx

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	meter = otel.Meter("tech-challenge/http")

	requestCount, _    = meter.Int64Counter("http.requests.total")
	errorCount, _      = meter.Int64Counter("http.requests.errors")
	requestDuration, _ = meter.Float64Histogram("http.requests.duration_ms")
)

// MetricsMiddleware collects request count, duration, and errors.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		attrs := []attribute.KeyValue{
			attribute.String("method", r.Method),
			attribute.String("path", r.URL.Path),
		}

		// wrap writer to capture status code
		rr := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rr, r)

		duration := time.Since(start).Seconds() * 1000 // ms
		requestCount.Add(r.Context(), 1, metric.WithAttributes(attrs...))
		requestDuration.Record(r.Context(), duration, metric.WithAttributes(attrs...))
		if rr.status >= 400 {
			errorCount.Add(r.Context(), 1, metric.WithAttributes(attrs...))
		}
	})
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
