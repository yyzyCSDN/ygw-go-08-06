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
	tx, err := m.Driver.Begin(ctx, m.Options)
	if err != nil {
		return err
	}
	// A driver may report a not-ready connection by returning a nil
	// transaction together with a nil error. Treat that as an explicit
	// creation failure so the business callback never runs against a nil
	// transaction (which would panic on the first balance read).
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
