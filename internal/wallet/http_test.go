package wallet_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lozynskyi/payments-system/internal/wallet"
)

// newAPI returns the wallet API on the test database, wired up like main does.
func newAPI(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	wallet.NewHandler(wallet.NewService(newStore(t))).Register(mux)
	return mux
}

// call sends one request to api, and returns the recorded response.
func call(api http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	api.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rr
}

// decode reads a JSON response into a T, the way a client would.
func decode[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rr.Body, err)
	}
	return v
}
