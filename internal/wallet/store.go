// Package wallet is the wallet service: account, balance, and the ledger
package wallet

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lozynskyi/payments-system/internal/wallet/walletdb"
)

// The generated models doubles our domain types for now.The aliases mean
// callers only ever import package wallet newer walletdb
type (
	Account        = walletdb.Account
	AccountBalance = walletdb.AccountBalance
	Entry          = walletdb.Entry
	NewAccount     = walletdb.CreateAccountParams
	Direction      = walletdb.EntryDirection
)

const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit
)

// ErrAccountNotFound returned when an account not found
var ErrAccountNotFound = errors.New("wallet: account not found")

// Store is a wallet data access layer (repository) its wrap sqlc query and owns database transaction
type Store struct {
	poll *pgxpool.Pool
	q    *walletdb.Queries
}

// NewStore returns a Store that's run a query on pool
func NewStore(poll *pgxpool.Pool) *Store {
	return &Store{poll: poll, q: walletdb.New(poll)}
}
