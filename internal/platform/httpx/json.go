package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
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
func writeBody(w http.ResponseWriter, status int, body []byte) {}
