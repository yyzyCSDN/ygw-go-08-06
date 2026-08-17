package txscope

type transactionSnapshot struct {
	balances map[string]int64
	ledger   []LedgerEntry
}

func WithSavepoint(scope *Scope, work func() error) error {
	tx, ok := scope.tx.(*memoryTx)
	if !ok {
		return work()
	}
	snapshot := transactionSnapshot{balances: make(map[string]int64, len(tx.balances)), ledger: cloneLedger(tx.ledger)}
	for id, balance := range tx.balances {
		snapshot.balances[id] = balance
	}
	if err := work(); err != nil {
		tx.balances = snapshot.balances
		tx.ledger = snapshot.ledger
		return err
	}
	return nil
}
