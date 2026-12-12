package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxBodyBytes = 1 << 20 //1MiB

func WriteJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		Error(w, r, fmt.Errorf("encoder response: %w", err))
		return
	}
	writeBody(w, status, body)
}

func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err := w.Write(append(body, '\n'))
	if err != nil {
		return
	}
}

// DecodeJSON reads request body into dist. Problem returned as error 400 or 413
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return decodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return badRequest("body must contain single json value")
	}
	return nil
}

// requestError is invalid JSON error not some action we do.
type requestError struct {
	status int
	code   string
	msg    string
}

func (e *requestError) Error() string { return e.msg }

func badRequest(msg string) error {
	return &requestError{status: http.StatusBadRequest, code: "bad_request", msg: msg}
}

// decodeError turns encoding/json errors into a client can act on.
func decodeError(err error) error {
	var syntaxError *json.SyntaxError
	var typeError *json.UnmarshalTypeError
	var sizeError *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return badRequest("body must not be empty")
	case errors.As(err, &syntaxError):
		return badRequest(fmt.Sprintf("malformed JSON at byte: %d", syntaxError.Offset))
	case errors.Is(err, io.ErrUnexpectedEOF):
		return badRequest("malformed JSON")
	case errors.As(err, &typeError):
		return badRequest(fmt.Sprintf("field %q must be of type: %s", typeError.Field, typeError.Type))
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		//encoding/json has no error type for this case, only the message
		return badRequest(strings.TrimPrefix(err.Error(), "json: unknown"))
	case errors.As(err, &sizeError):
		msg := fmt.Sprintf("body must be at most %d bytes", sizeError.Limit)
		return &requestError{http.StatusRequestEntityTooLarge, "body_too_large", msg}
	default:
		return badRequest("invalid JSON body")
	}
}
