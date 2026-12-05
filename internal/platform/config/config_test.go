package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lozynskyi/payments-system/internal/platform/config"
)

func TestReportsEveryProblem(t *testing.T) {
	vars := map[string]string{"PORT": "test", "MODE": "test", "NAME": " "}
	env := config.New(func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	})
	port := env.Int("PORT", 8080)
	env.OneOf("MODE", "sage", "safe", "strict")
	env.Required("NAME")
	timeout := env.Duration("TIMEOUT", 10*time.Second)
	if port != 8080 || timeout != 10*time.Second {
		t.Errorf("expected port to be 8080 and timeout to be 10s, got %d and %s", port, timeout)
	}
	err := env.Err()
	if err == nil {
		t.Fatalf("want an error got nil")
	}
	for _, key := range []string{"PORT", "MODE", "NAME"} {
		if !strings.Contains(err.Error(), key+":") {
			t.Errorf("error doesnt mention  %s\n %v", key, err)
		}
	}
}
