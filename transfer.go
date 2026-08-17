package txscope

import (
	"context"
	"time"
)

func Transfer(ctx context.Context, scope *Scope, from, to string, amount int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fromBalance, err := scope.tx.Balance(from)
	if err != nil {
		return err
	}
	toBalance, err := scope.tx.Balance(to)
	if err != nil {
		return err
	}
	if amount <= 0 || fromBalance < amount {
		return ErrInsufficient
	}
	if err := scope.tx.SetBalance(from, fromBalance-amount); err != nil {
		return err
	}
	if err := scope.tx.SetBalance(to, toBalance+amount); err != nil {
		return err
	}
	return scope.tx.AppendLedger(LedgerEntry{From: from, To: to, Amount: amount, At: time.Now()})
}
