package txscope

import "errors"

var (
	ErrNilTransaction = errors.New("driver returned nil transaction")
	ErrClosed         = errors.New("transaction is closed")
	ErrAccountMissing = errors.New("account not found")
	ErrInsufficient   = errors.New("insufficient balance")
	ErrSerialization  = errors.New("serialization conflict")
	ErrReadOnly       = errors.New("read-only transaction")
)
