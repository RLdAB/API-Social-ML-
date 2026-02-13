package middlewares

import (
	"net/http"
	"time"
)

type timingResponseWriter struct {
	http.ResponseWriter
	start       time.Time
	wroteHeader bool
}

func (tw *timingResponseWriter) WriteHeader(statusCode int) {
	if !tw.wroteHeader {
		tw.wroteHeader = true
		// Setar antes de enviiar ao headers
		tw.Header().Set("X-Response-Time", time.Since(tw.start).String())
	}
	tw.ResponseWriter.WriteHeader(statusCode)
}

func (tw *timingResponseWriter) Write(b []byte) (int, error) {
	// Se ninguém chamou WriteHeader explicitamente, Write chama implicitamente 200
	if !tw.wroteHeader {
		tw.WriteHeader(http.StatusOK)
	}
	return tw.ResponseWriter.Write(b)
}

// ResponseTimeHeader adiciona o header X-Response-Time em todas as respostas.
func ResponseTimeHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &timingResponseWriter{
			ResponseWriter: w,
			start:          time.Now(),
		}
		next.ServeHTTP(tw, r)
	})
}
