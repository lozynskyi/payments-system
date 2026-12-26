package wallet

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lozynskyi/payments-system/internal/wallet/walletdb"
)

// Posting represents a one line in a transaction: money in or out in a one account.
type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

// NewTransaction represents a single transaction we want to record.
type NewTransaction struct {
	Description string
	Postings    []Posting
}

// Transaction is a posted journal entry with its entries (journal lines)
type Transaction struct {
	walletdb.Transaction
	Entries []Entry `json:"entries"`
}

// inTx runs fn inside a database transaction handing it queries bounding to that transaction.It commits when
// fn returns nil or rolls back otherwise.
func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.poll.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	// Rollback on error is no-op once the transaction has committed, so deffer covers return or panic
	defer tx.Rollback(ctx)

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	// Deferred constrains like balance check runs here at commit
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// PostTransaction records transactions and all entries automatically: stored all lines or nothing.
// Postgres rejects the whole thing at a commit if credit and debit are not balanced
func (s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {
	var posted Transaction
	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		var err error
		posted, err = insertTransaction(ctx, q, nt)
		return err
	})
	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}
	return posted, nil
}

// insertTransaction inserts a transaction and its entries with q, which must
// be bound to a database transaction: on its own, it isn't atomic.
func insertTransaction(ctx context.Context, q *walletdb.Queries, nt NewTransaction) (Transaction, error) {
	journal, err := q.CreateTransaction(ctx, nt.Description)
	if err != nil {
		return Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	posted := Transaction{Transaction: journal}
	for _, p := range nt.Postings {
		entry, err := q.CreateEntry(ctx, walletdb.CreateEntryParams{
			TransactionID: journal.ID,
			AccountID:     p.AccountID,
			Direction:     p.Direction,
			Amount:        p.Amount,
			Currency:      p.Currency,
		})
		if err != nil {
			return Transaction{}, fmt.Errorf("insert entry: %w", err)
		}
		posted.Entries = append(posted.Entries, entry)
	}
	return posted, nil
}
