package txscope

import (
	"context"
	"errors"
	"testing"
	"time"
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

type waitingDriver struct{}

func (waitingDriver) Begin(ctx context.Context, _ Options) (Transaction, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(200 * time.Millisecond):
		return nil, errors.New("begin kept waiting")
	}
}

func TestWithinPassesCancellationToBegin(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	started := time.Now()
	err := (Manager{Driver: waitingDriver{}}).Within(ctx, func(context.Context, *Scope) error { return nil })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > 100*time.Millisecond {
		t.Fatalf("begin cancellation took %s", elapsed)
	}
}
