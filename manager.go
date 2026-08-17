package txscope

import "context"

type Manager struct {
	Driver  Driver
	Options Options
}

func (m Manager) Within(ctx context.Context, work func(context.Context, *Scope) error) error {
	if existing := ScopeFromContext(ctx); existing != nil {
		return work(ctx, existing)
	}
	// Propagate the request context into transaction creation so a deadline or
	// cancellation reaches the driver's begin phase. If begin fails, there is
	// no transaction to clean up; if it succeeds, the transaction proceeds through
	// the normal work/commit/rollback lifecycle unaffected by the signal.
	tx, err := m.Driver.Begin(ctx, m.Options)
	if err != nil {
		return err
	}
	if tx == nil {
		return ErrNilTransaction
	}
	scope := &Scope{tx: tx}
	workCtx := context.WithValue(ctx, scopeKey{}, scope)
	if err := work(workCtx, scope); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return err
	}
	for _, hook := range scope.Hooks() {
		hook()
	}
	return nil
}
