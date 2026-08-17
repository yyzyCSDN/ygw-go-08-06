package txscope

import (
	"context"
	"testing"
)

// TestHooksViewIsSnapshot guards against an ownership bug where the slice
// returned by Scope.Hooks() aliased the transaction's registered callbacks.
//
// Before commit, monitoring code reads Hooks() for statistics and then mutates
// the returned slice (replacing, growing, or re-slicing elements). Those
// mutations must not reach the callbacks executed at commit time, and the
// registered callback order must be preserved.
func TestHooksViewIsSnapshot(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "alice", Balance: 100})
	manager := Manager{Driver: driver}

	var fired []int
	var impostorFired int
	hook := func(id int) func() {
		return func() { fired = append(fired, id) }
	}
	impostor := func() { impostorFired++ }

	err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		scope.AfterCommit(hook(1))
		scope.AfterCommit(hook(2))
		scope.AfterCommit(hook(3))

		// Monitoring reads the registered callbacks for statistics, then mutates
		// the returned view. None of these mutations may affect the callbacks
		// that run at commit time.
		view := scope.Hooks()
		if len(view) != 3 {
			t.Fatalf("expected 3 hooks in view, got %d", len(view))
		}
		// Replace every element with the impostor callback.
		for i := range view {
			view[i] = impostor
		}
		// Grow the view past its capacity; the reallocation must not leak back
		// into the registered callbacks either.
		view = append(view, impostor, impostor)
		// Destructively re-slice the view.
		view = view[:0]

		// A fresh view taken afterward still reflects the original registrations,
		// in their original order.
		again := scope.Hooks()
		if len(again) != 3 {
			t.Fatalf("expected 3 registered hooks after view mutation, got %d", len(again))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if impostorFired != 0 {
		t.Fatalf("impostor callback should never fire, fired %d times", impostorFired)
	}
	if len(fired) != 3 || fired[0] != 1 || fired[1] != 2 || fired[2] != 3 {
		t.Fatalf("expected callbacks to fire in order [1 2 3], got %v", fired)
	}
}

// TestHooksViewOrderIsolatesMutation asserts specifically that reordering the
// returned view does not change the order in which the registered callbacks
// fire at commit time.
func TestHooksViewOrderIsolatesMutation(t *testing.T) {
	driver := NewMemoryDriver(Account{ID: "alice", Balance: 100})
	manager := Manager{Driver: driver}

	var fired []int
	hook := func(id int) func() {
		return func() { fired = append(fired, id) }
	}

	err := manager.Within(context.Background(), func(ctx context.Context, scope *Scope) error {
		scope.AfterCommit(hook(1))
		scope.AfterCommit(hook(2))
		scope.AfterCommit(hook(3))

		// Monitoring reverses the view in place.
		view := scope.Hooks()
		for i, j := 0, len(view)-1; i < j; i, j = i+1, j-1 {
			view[i], view[j] = view[j], view[i]
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(fired) != 3 || fired[0] != 1 || fired[1] != 2 || fired[2] != 3 {
		t.Fatalf("expected callbacks to fire in order [1 2 3], got %v", fired)
	}
}
