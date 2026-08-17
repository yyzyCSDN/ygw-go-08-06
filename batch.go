package txscope

import "context"

type TransferRequest struct {
	From, To string
	Amount   int64
}

func ApplyBatch(ctx context.Context, scope *Scope, requests []TransferRequest) error {
	for _, request := range requests {
		if err := Transfer(ctx, scope, request.From, request.To, request.Amount); err != nil {
			return err
		}
	}
	return nil
}
