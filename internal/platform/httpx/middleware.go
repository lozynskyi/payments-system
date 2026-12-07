// Package httpx is the HTTP plumbing every service shares: middkeware, JSON, helpers and one
// consistent way to turn errors into response.
package httpx

import (
	"net/http"
	"slices"
)

// Middleware wraps a handler to add behavior around every request.
type Middleware func(http.Handler) http.Handler

// Chain wraps h in mw. The first middleware is the outermost: it sees the request first, and the response last.
func Chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}

// statusRecorder is a ResponseWriter that remembers the status code and counts the bytes written which the standard
// ResponseWriter doesn't expose.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK // Write without WriteHeader means 200
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

// Unwrap lets http.ResponseController  reach the real ResponseWriter, for features like Flush that our wrapper doesn't
// implement itself.
func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
