package txscope

import "context"

type Transaction interface {
	Balance(string) (int64, error)
	SetBalance(string, int64) error
	AppendLedger(LedgerEntry) error
	Ledger() []LedgerEntry
	Commit() error
	Rollback() error
}

type Driver interface {
	Begin(context.Context, Options) (Transaction, error)
}
