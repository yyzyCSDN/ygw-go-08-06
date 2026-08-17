package txscope

import (
	"context"
	"errors"
	"testing"
)

func TestWithinCommitAndRollback(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "alice", Balance: 100}, Account{ID: "bob", Balance: 20})
	manager := Manager{Driver: driver, Options: Options{Isolation: Serializable}}
	if err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error { return Transfer(ctx, scope, "alice", "bob", 30) }); err != nil {
		t.Fatal(err)
	}
	if balance, _ := driver.Balance("alice"); balance != 70 {
		t.Fatalf("alice balance %d", balance)
	}
	sentinel := errors.New("cancel transfer")
	err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		_ = Transfer(ctx, scope, "alice", "bob", 10)
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("unexpected error %v", err)
	}
	if balance, _ := driver.Balance("alice"); balance != 70 {
		t.Fatalf("rollback left balance %d", balance)
	}
}

type nilDriver struct{}

func (nilDriver) Begin(context.Context, Options) (Transaction, error) { return nil, nil }

func TestWithinRejectsNilTransaction(t *testing.T) {
	err := (Manager{Driver: nilDriver{}}).Within(context.Background(), func(_ context.Context, scope *Scope) error {
		_, err := scope.Transaction().Balance("account")
		return err
	})
	if !errors.Is(err, ErrNilTransaction) {
		t.Fatalf("expected nil transaction error, got %v", err)
	}
}
