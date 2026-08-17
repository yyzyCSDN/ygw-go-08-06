package txscope

import "time"

type LedgerEntry struct {
	From, To string
	Amount   int64
	At       time.Time
}

func cloneLedger(entries []LedgerEntry) []LedgerEntry { return append([]LedgerEntry(nil), entries...) }
