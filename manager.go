package txscope

import "context"

type Manager struct {
	Driver  Driver
	Options Options
}

func (m Manager) Within(ctx context.Context, work func(context.Context, *Scope) error) error {
	if existing := ScopeFromContext(ctx); existing != nil {
		return WithSavepoint(existing, func() error {
			return work(ctx, existing)
		})
	}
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
