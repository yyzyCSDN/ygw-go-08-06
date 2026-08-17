package txscope

import (
	"context"
	"errors"
	"testing"
)

// nilBeginDriver simulates a transaction driver whose connection is not ready:
// it reports a successful Begin (nil error) but hands back a nil transaction.
// Before the fix this caused Manager.Within to enter the business callback with
// a nil *Scope.tx, panicking on the first Balance read.
type nilBeginDriver struct{}

func (nilBeginDriver) Begin(context.Context, Options) (Transaction, error) { return nil, nil }

// TestWithinRejectsNilTransaction guards the abnormal driver path: when Begin
// returns (nil, nil) the caller must receive an explicit creation failure
// (ErrNilTransaction) and the business callback must not execute.
func TestWithinRejectsNilTransaction(t *testing.T) {
	manager := Manager{Driver: nilBeginDriver{}, Options: Options{Isolation: Serializable}}

	invoked := false
	err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		invoked = true
		return nil
	})
	if invoked {
		t.Fatal("business callback executed for a nil transaction")
	}
	if !errors.Is(err, ErrNilTransaction) {
		t.Fatalf("expected ErrNilTransaction, got %v", err)
	}
}

// TestWithinNormalDriverCommitAndRollback guards the normal driver path after
// the fix: a committed transfer must persist and run AfterCommit hooks, while a
// business-error return must roll the transfer back and must not run hooks.
func TestWithinNormalDriverCommitAndRollback(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "alice", Balance: 100}, Account{ID: "bob", Balance: 20})
	manager := Manager{Driver: driver, Options: Options{Isolation: Serializable}}

	// Commit path: balances move and the commit hook fires exactly once.
	hookRan := 0
	if err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		scope.AfterCommit(func() { hookRan++ })
		return Transfer(ctx, scope, "alice", "bob", 30)
	}); err != nil {
		t.Fatal(err)
	}
	if balance, _ := driver.Balance("alice"); balance != 70 {
		t.Fatalf("commit alice balance %d, want 70", balance)
	}
	if balance, _ := driver.Balance("bob"); balance != 50 {
		t.Fatalf("commit bob balance %d, want 50", balance)
	}
	if hookRan != 1 {
		t.Fatalf("commit hook ran %d times, want 1", hookRan)
	}

	// Rollback path: a business error must undo the transfer and skip hooks.
	sentinel := errors.New("cancel transfer")
	hookRan = 0
	err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		scope.AfterCommit(func() { hookRan++ })
		_ = Transfer(ctx, scope, "alice", "bob", 10)
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
	if balance, _ := driver.Balance("alice"); balance != 70 {
		t.Fatalf("rollback alice balance %d, want 70", balance)
	}
	if balance, _ := driver.Balance("bob"); balance != 50 {
		t.Fatalf("rollback bob balance %d, want 50", balance)
	}
	if hookRan != 0 {
		t.Fatalf("hook ran %d times on rollback, want 0", hookRan)
	}
}
