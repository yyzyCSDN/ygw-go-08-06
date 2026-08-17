package main

import (
	"context"
	txscope "example.com/ygw-go-08-06"
	"fmt"
)

func main() {
	driver := txscope.NewMemoryDriver(txscope.Account{ID: "alice", Balance: 100}, txscope.Account{ID: "bob", Balance: 25})
	manager := txscope.Manager{Driver: driver, Options: txscope.Options{Isolation: txscope.Serializable}}
	err := manager.Within(context.Background(), func(ctx context.Context, scope *txscope.Scope) error {
		return txscope.Transfer(ctx, scope, "alice", "bob", 40)
	})
	if err != nil {
		panic(err)
	}
	alice, _ := driver.Balance("alice")
	bob, _ := driver.Balance("bob")
	fmt.Printf("committed transfer: alice=%d bob=%d\n", alice, bob)
}
