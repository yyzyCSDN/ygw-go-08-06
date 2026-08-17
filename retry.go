package txscope

import (
	"context"
	"errors"
	"fmt"
)

func RetrySerialization(ctx context.Context, attempts int, work func() error) error {
	var last error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = work()
		if last == nil || !errors.Is(last, ErrSerialization) {
			return last
		}
	}
	return fmt.Errorf("transaction retries exhausted: %v", last)
}
