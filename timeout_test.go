package txscope

import (
	"context"
	"errors"
	"testing"
	"time"
)

// slowBeginDriver models a database driver stuck in the transaction-creation
// wait phase. Begin blocks until either ctx is canceled (returning the context
// error, like a well-behaved driver that respects the request signal) or its
// release channel is closed (returning a driver-specific error, modelling the
// driver's own wait completing). It only needs to satisfy the Driver interface.
type slowBeginDriver struct {
	release chan struct{}
}

func (d *slowBeginDriver) Begin(ctx context.Context, options Options) (Transaction, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-d.release:
		return nil, ErrSerialization
	}
}

// TestWithinBeginPropagatesContextDeadline verifies that a request deadline is
// propagated into transaction creation. When the driver is stuck beginning a
// transaction, Within must surface the context error (deadline exceeded) as soon
// as the deadline elapses, rather than waiting for the driver's own wait to end
// and returning a driver error.
func TestWithinBeginPropagatesContextDeadline(t *testing.T) {
	driver := &slowBeginDriver{release: make(chan struct{})}
	manager := Manager{Driver: driver, Options: Options{Isolation: Serializable}}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Safety net: if the deadline is not propagated into Begin (the bug), the
	// driver would block on context.Background().Done() forever. Close release
	// well past the deadline so the test fails fast with a driver error instead
	// of hanging.
	fallback := time.AfterFunc(2*time.Second, func() { close(driver.release) })
	defer fallback.Stop()

	start := time.Now()
	err := manager.Within(ctx, func(ctx context.Context, scope *Scope) error {
		t.Fatal("work must not execute when transaction creation is canceled")
		return nil
	})
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v (elapsed %v)", err, elapsed)
	}
	if elapsed > time.Second {
		t.Fatalf("cancellation did not end transaction creation promptly, elapsed %v", elapsed)
	}
}

// TestWithinBeginRespectsAlreadyCanceledContext verifies that an already-canceled
// context short-circuits transaction creation through the same propagation path,
// returning context.Canceled and never invoking work.
func TestWithinBeginRespectsAlreadyCanceledContext(t *testing.T) {
	driver := &slowBeginDriver{release: make(chan struct{})}
	manager := Manager{Driver: driver, Options: Options{Isolation: Serializable}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fallback := time.AfterFunc(2*time.Second, func() { close(driver.release) })
	defer fallback.Stop()

	err := manager.Within(ctx, func(ctx context.Context, scope *Scope) error {
		t.Fatal("work must not run on an already-canceled context")
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

// TestWithinSuccessfulTransactionNotAffectedByDeadline verifies that forwarding
// the request context into Begin does not undermine transactions that are
// created successfully: with a deadline well in the future, the transaction
// commits, balances move, and AfterCommit hooks fire.
func TestWithinSuccessfulTransactionNotAffectedByDeadline(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "alice", Balance: 100}, Account{ID: "bob", Balance: 20})
	manager := Manager{Driver: driver, Options: Options{Isolation: Serializable}}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	hookRan := false
	err := manager.Within(ctx, func(ctx context.Context, scope *Scope) error {
		scope.AfterCommit(func() { hookRan = true })
		return Transfer(ctx, scope, "alice", "bob", 30)
	})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !hookRan {
		t.Fatal("AfterCommit hook did not run")
	}
	if balance, _ := driver.Balance("alice"); balance != 70 {
		t.Fatalf("alice balance %d", balance)
	}
	if balance, _ := driver.Balance("bob"); balance != 50 {
		t.Fatalf("bob balance %d", balance)
	}
}
