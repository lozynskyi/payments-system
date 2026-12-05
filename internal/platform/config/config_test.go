package config_test

import (
	"testing"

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
	
}
