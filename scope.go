package txscope

import "context"

type scopeKey struct{}

type Scope struct {
	tx    Transaction
	hooks []func()
}

func ScopeFromContext(ctx context.Context) *Scope {
	scope, _ := ctx.Value(scopeKey{}).(*Scope)
	return scope
}
func (s *Scope) Transaction() Transaction { return s.tx }
func (s *Scope) AfterCommit(hook func()) {
	if hook != nil {
		s.hooks = append(s.hooks, hook)
	}
}
// Hooks returns a snapshot of the registered after-commit callbacks.
//
// The returned slice is a copy: callers (e.g. monitoring code that inspects the
// list for statistics before commit) may freely mutate, re-slice, or append to it
// without affecting the callbacks that the transaction will execute at commit
// time. The original registration order is preserved.
func (s *Scope) Hooks() []func() {
	out := make([]func(), len(s.hooks))
	copy(out, s.hooks)
	return out
}
