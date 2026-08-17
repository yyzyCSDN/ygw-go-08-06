package txscope

import (
	"context"
	"testing"
)

func TestNestedScopeCompletes(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "a", Balance: 50}, Account{ID: "b", Balance: 0})
	manager := Manager{Driver: driver}
	err := manager.Within(context.Background(), func(ctx context.Context, outer *Scope) error {
		return manager.Within(ctx, func(ctx context.Context, inner *Scope) error {
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSavepointRestoresPartialBatch(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "a", Balance: 50}, Account{ID: "b", Balance: 0})
	manager := Manager{Driver: driver}
	_ = manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		_ = WithSavepoint(scope, func() error { _ = Transfer(ctx, scope, "a", "b", 10); return ErrSerialization })
		balance, _ := scope.tx.Balance("a")
		if balance != 50 {
			t.Fatalf("savepoint balance %d", balance)
		}
		return nil
	})
}
