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

var ErrAccountNotFound = errors.New("wallet: account not found")

type Store struct {
	poll *pgxpool.Pool
	q    *walletdb.Queries
}
