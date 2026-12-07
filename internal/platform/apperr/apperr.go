// Package apperr defines the errors our service share. They describe what went wrong not how to report it:
// HTTP, gRpc, map them to codes.
package apperr

import "errors"

// Wrap these to add detail: fmt.Error("accont %s: %w, id, apperr.ErrNotFound).
var (
	// ErrNotFound means the request resource doesn't exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict mens the request clashes with current stat, such as creating something already exists.
	ErrConflict = errors.New("conflict")
)

// ValidationError reports which field of request are invalid, and why.
type ValidationError struct {
	Fields map[string]string
}

// Add records a problem with one field.
func (v *ValidationError) Add(field, problem string) {
	if v.Fields == nil {
		v.Fields = make(map[string]string)
	}
	v.Fields[field] = problem
}
