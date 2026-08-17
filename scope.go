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
func (s *Scope) Hooks() []func() { return append([]func(){}, s.hooks...) }
