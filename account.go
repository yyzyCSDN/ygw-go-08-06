package txscope

type Account struct {
	ID      string
	Balance int64
}

func (a Account) Valid() bool { return a.ID != "" && a.Balance >= 0 }
