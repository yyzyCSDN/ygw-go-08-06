package txscope

import (
	"context"
	"sync"
)

type MemoryDriver struct {
	mu       sync.RWMutex
	balances map[string]int64
	ledger   []LedgerEntry
}

func NewMemoryDriver(accounts ...Account) *MemoryDriver {
	d := &MemoryDriver{balances: make(map[string]int64)}
	for _, account := range accounts {
		if account.Valid() {
			d.balances[account.ID] = account.Balance
		}
	}
	return d
}

func (d *MemoryDriver) Begin(ctx context.Context, options Options) (Transaction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	balances := make(map[string]int64, len(d.balances))
	for id, balance := range d.balances {
		balances[id] = balance
	}
	return &memoryTx{driver: d, balances: balances, ledger: cloneLedger(d.ledger), options: options}, nil
}

func (d *MemoryDriver) Balance(id string) (int64, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	balance, ok := d.balances[id]
	return balance, ok
}

type memoryTx struct {
	driver   *MemoryDriver
	balances map[string]int64
	ledger   []LedgerEntry
	options  Options
	closed   bool
}

func (t *memoryTx) Balance(id string) (int64, error) {
	if t.closed {
		return 0, ErrClosed
	}
	balance, ok := t.balances[id]
	if !ok {
		return 0, ErrAccountMissing
	}
	return balance, nil
}
func (t *memoryTx) SetBalance(id string, balance int64) error {
	if t.closed {
		return ErrClosed
	}
	if t.options.ReadOnly {
		return ErrReadOnly
	}
	if _, ok := t.balances[id]; !ok {
		return ErrAccountMissing
	}
	t.balances[id] = balance
	return nil
}
func (t *memoryTx) AppendLedger(entry LedgerEntry) error {
	if t.closed {
		return ErrClosed
	}
	if t.options.ReadOnly {
		return ErrReadOnly
	}
	t.ledger = append(t.ledger, entry)
	return nil
}
func (t *memoryTx) Ledger() []LedgerEntry { return cloneLedger(t.ledger) }
func (t *memoryTx) Commit() error {
	if t.closed {
		return ErrClosed
	}
	t.driver.mu.Lock()
	defer t.driver.mu.Unlock()
	t.driver.balances = t.balances
	t.driver.ledger = cloneLedger(t.ledger)
	t.closed = true
	return nil
}
func (t *memoryTx) Rollback() error {
	if t.closed {
		return ErrClosed
	}
	t.closed = true
	return nil
}
