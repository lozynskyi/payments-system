package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lozynskyi/payments-system/internal/platform/httpx"
)

func TestRequestID(t *testing.T) {
	tests := []struct {
		name, header string
		keep         bool
	}{
		{"generated when missing", "", false},
		{"kept when valid", "checkout-7f3a", true},
		{"replaced when invalid", "bad id\nlevel=ERROR", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen string
			h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = httpx.RequestIDFrom(r.Context())
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(httpx.RequestIDHeader, tt.header)
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, req)

			got := rr.Header().Get(httpx.RequestIDHeader)
			if got == "" || got != seen {
				t.Fatalf("response ID %q, handler saw %q: want the same, non-empty ID", got, seen)
			}
			if (got == tt.header) != tt.keep {
				t.Errorf("ID = %q for header %q, keep = %v", got, tt.header, tt.keep)
			}
		})
	}
}
