// Package wallet is the wallet service: account, balance, and the ledger
package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lozynskyi/payments-system/internal/platform/apperr"
	"github.com/lozynskyi/payments-system/internal/wallet/walletdb"
)

// The generated models doubles our domain types for now.The aliases mean
// callers only ever import package wallet newer wallet
type (
	Account        = walletdb.Account
	AccountBalance = walletdb.AccountBalance
	Entry          = walletdb.Entry
	NewAccount     = walletdb.CreateAccountParams
	Direction      = walletdb.EntryDirection
	Kind           = walletdb.AccountKind
)

const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit

	KindWallet = walletdb.AccountKindWallet
	KindSystem = walletdb.AccountKindSystem
)

// ErrAccountNotFound returned when an account not exists. It wraps apperr.ErrNotFound so the HTTP layer answers with 404
var ErrAccountNotFound = fmt.Errorf("account %w", apperr.ErrNotFound)

// ErrorAccountExists returned when an account already exists on wallet and currency.
// One system account per name and currency.
var ErrorAccountExists = fmt.Errorf("%w account already exists", apperr.ErrConflict)

// Store is a wallet data access layer (repository) its wrap sqlc query and owns database transaction
type Store struct {
	poll *pgxpool.Pool
	q    *walletdb.Queries
}

// NewStore returns a Store that's run a query on pool
func NewStore(poll *pgxpool.Pool) *Store {
	return &Store{poll: poll, q: walletdb.New(poll)}
}

// CreateAccount creates a new account. Owner id is nil for a system account
func (s *Store) CreateAccount(ctx context.Context, a NewAccount) (Account, error) {
	acc, err := s.q.CreateAccount(ctx, a)
	if isUniqueViolation(err) {
		return Account{}, ErrorAccountExists
	}
	if err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}
	return acc, nil
}

// Account returns an account by id
func (s *Store) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account: %w", err)
	}
	return acc, nil
}

// SystemAccount returns a system account by name and currency like a settlement account for USD
func (s *Store) SystemAccount(ctx context.Context, name, cur string) (Account, error) {
	acc, err := s.q.GetSystemAccount(ctx, walletdb.GetSystemAccountParams{Name: name, Currency: cur})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get system account: %s %s: %w", name, cur, err)
	}
	return acc, nil
}

// Balance returns an account balance, derived from its entries, by the account_balance view.
// Amounts are minor units of the account currency.
func (s *Store) Balance(ctx context.Context, id uuid.UUID) (AccountBalance, error) {
	b, err := s.q.GetAccountBalance(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccountBalance{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountBalance{}, fmt.Errorf("get account balance: %w", err)
	}
	return b, nil
}

// Entries return a page of one account entries, newest first. Pass 0 for the first page,
// then id of the last entry received
func (s *Store) Entries(ctx context.Context, id uuid.UUID, before int64, limit int32) ([]Entry, error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	entries, err := s.q.ListEntriesByAccount(ctx, walletdb.ListEntriesByAccountParams{
		AccountID: id,
		BeforeID:  before,
		PageSize:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	return entries, nil
}

// isUniqueViolation returns true if the error is a unique violation
func isUniqueViolation(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == "23505"
}
