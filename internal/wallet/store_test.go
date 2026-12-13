package wallet_test

import (
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/lozynskyi/payments-system/internal/platform/postgres"
	"github.com/lozynskyi/payments-system/internal/wallet"
)

func newStore(t *testing.T) *wallet.Store {
	t.Helper()
	dsn := os.Getenv("WALLET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WALLET_TEST_DATABASE_URL not set, skipping integration tests")
	}
	pool, err := postgres.NewPool(t.Context(), dsn, 4)

	if err != nil {
		t.Fatalf("connect %v", err)
	}
	t.Cleanup(pool.Close)
	return wallet.NewStore(pool)
}

// newAccount opens a USD wallet for a new owner, so every test has its own data.
func newAccount(t *testing.T, s *wallet.Store, name string, side wallet.Direction) uuid.UUID {
	t.Helper()
	acc, err := s.CreateAccount(t.Context(), wallet.NewAccount{
		Kind:          wallet.KindWallet,
		OwnerID:       new(uuid.New()),
		Name:          name,
		Currency:      "USD",
		NormalBalance: side,
	})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}
	return acc.ID
}

func balance(t *testing.T, s *wallet.Store, id uuid.UUID) int64 {
	t.Helper()
	b, err := s.Balance(t.Context(), id)
	if err != nil {
		t.Fatalf("get balance: %v", err)
	}
	return b.Balance
}

func TestPostTransaction(t *testing.T) {
	t.Parallel()
	s := newStore(t)

	bank := newAccount(t, s, "bank", wallet.Debit)
	ann := newAccount(t, s, "ann", wallet.Credit)
	tx, err := s.PostTransaction(t.Context(), wallet.NewTransaction{
		Description: "Ann deposited 50",
		Postings: []wallet.Posting{
			{AccountID: bank, Amount: 5000, Direction: wallet.Debit, Currency: "USD"},
			{AccountID: ann, Amount: 5000, Direction: wallet.Credit, Currency: "USD"},
		},
	})
	if err != nil {
		t.Fatalf("post transaction: %v", err)
	}
	if got := balance(t, s, bank); got != 5000 {
		t.Errorf("bank balance = %d, want 5000", got)
	}
	if got := balance(t, s, ann); got != 5000 {
		t.Errorf("ann balance = %d, want 5000", got)
	}
	entries, err := s.Entries(t.Context(), ann, 0, 10)
	if err != nil {
		t.Fatalf("get entries: %v", err)
	}
	if len(entries) != 1 || entries[0].TransactionID != tx.ID {
		t.Errorf("got %d entries, want 1 transaction %s", len(entries), tx.ID)
	}
}

func TestPostTransactionRejectUnbalanced(t *testing.T) {
	t.Parallel()
	s := newStore(t)

	ann := newAccount(t, s, "ann", wallet.Credit)
	bob := newAccount(t, s, "bob", wallet.Credit)
	_, err := s.PostTransaction(t.Context(), wallet.NewTransaction{
		Description: "Ann pay 20 bob",
		Postings: []wallet.Posting{
			{AccountID: ann, Amount: 2000, Direction: wallet.Debit, Currency: "USD"},
			{AccountID: bob, Amount: 1500, Direction: wallet.Credit, Currency: "USD"},
		},
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("got error %v, want 23514 from postgres", err)
	}
	t.Logf("rejected from postgres: %v", pgErr.Message)
	if got := balance(t, s, ann); got != 0 {
		t.Errorf("ann balance = %d, want 0", got)
	}
	if got := balance(t, s, bob); got != 0 {
		t.Errorf("bob balance = %d, want 0", got)
	}
}

func TestAccountNotFound(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	_, err := s.Account(t.Context(), uuid.New())
	if !errors.Is(err, wallet.ErrAccountNotFound) {
		t.Fatalf("got error %v, want ErrAccountNotFound", err)
	}
}
