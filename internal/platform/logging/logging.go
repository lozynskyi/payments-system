// Package logging sets up structured logging with log/slog
package logging

import (
	"io"
	"log/slog"
)

// Options to configure a logger
type Options struct {
	Service string
	Version string
	Level   slog.Level
	Format  string // "text" from humans, "json" for log collectors
}

// New returns a logger that writes to w. Every line carries the service name and version, plus any attributes
// in the context with.
func New(w io.Writer, o Options) *slog.Logger {
	opts := &slog.HandlerOptions{Level: o.Level}
	var h slog.Handler
	if o.Format == "json" {
		h = slog.NewJSONHandler(w, opts)
	} else {
		h = slog.NewTextHandler(w, opts)
	}
	return slog.New(contextHandler{h}).With(
		slog.String("service", o.Service),
		slog.String("version", o.Version),
	)
}

// shortTime prints only time of day. Someone doesn't need the data in terminal, but log collector does.
func shortTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		a.Value = slog.StringValue(a.Value.Time().Format("15:04:05.000"))
	}
	return a
}

// ParseLevel parses debug, info, warn, error in upper/lover case.
func ParseLevel(s string) (slog.Level, error) {
	var l slog.Level
	err := l.UnmarshalText([]byte(s))
	return l, err
}
