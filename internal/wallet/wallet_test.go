package wallet_test

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/lozynskyi/payments-system/internal/platform/postgres"
	"github.com/lozynskyi/payments-system/internal/wallet"
)

func newStore(t *testing.T) *wallet.Store {
	t.Helper()
	dsn := os.Getenv("WALLET_DATABASE_URL")
	if dsn == "" {
		t.Skip("WALLET_DATABASE_URL not set, skipping integration tests")
	}
	pool, err := postgres.NewPool(t.Context(), dsn)
	if err != nil {
		t.Fatalf("connect %v", err)
	}
	t.Cleanup(pool.Close)
	return wallet.NewStore(pool)
}

func newAccount(t *testing.T, s *wallet.Store, name string, side wallet.Direction) uuid.UUID {
	t.Helper()
	acc, err := s.CreateAccount(t.Context(), wallet.NewAccount{
		Name:          name,
		Currency:      "USD",
		NormalBalance: side,
	})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}
	return acc.ID
}
