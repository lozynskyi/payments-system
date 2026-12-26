package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/lozynskyi/payments-system/internal/platform/apperr"
)

// errorBody is the shape of every error response, from every service.
type errorBody struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestId string            `json:"request_id,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// classify maps an error to an HTTP status and error code. Its place now how error became HTTP. The
// client branch on the code, never on message.
func classify(err error) (int, string) {
	var reqErr *requestError
	var valErr *apperr.ValidationError
	var ruleErr *apperr.RuleError
	switch {
	case errors.As(err, &reqErr):
		return reqErr.status, reqErr.code
	case errors.As(err, &valErr):
		return http.StatusUnprocessableEntity, "invalid_input"
	case errors.As(err, &ruleErr):
		return http.StatusUnprocessableEntity, ruleErr.Code
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict, "conflict"
	default:
		return http.StatusInternalServerError, "internal"
	}
}

// Error send err to the client as a JSON response. Client error show message, so wrap them with word a client
// can read. Anithyng else is our fault: it gets logged, and the client sees a generic message.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	status, code := classify(err)
	d := errorDetails{Code: code, Message: err.Error()}
	if valErr, ok := errors.AsType[*apperr.ValidationError](err); ok {
		d.Fields = valErr.Fields
	}
	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed", "err", err)
		d.Message = "internal server error"
	}
	writeError(w, r, status, d)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, d errorDetails) {
	d.RequestId = RequestIDFrom(r.Context())
	// A struct of strings always encodes, so thera not error to handle
	body, _ := json.Marshal(errorBody{Error: d})
	writeBody(w, status, body)
}

// NotFound answers request that match no route with JSON 404 instead net/http plain text one.
func NotFound(w http.ResponseWriter, r *http.Request) {
	Error(w, r, fmt.Errorf("route %w", apperr.ErrNotFound))
}
