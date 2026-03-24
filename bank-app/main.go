package main

import "fmt"

type BankAccount struct {
	Owner   string
	Balance float64
	ID      int
}

func main() {

	//Slices, like Lists
	accounts := []BankAccount{
		{Owner: "Alice", Balance: 1000.0, ID: 1},
		{Owner: "Bob", Balance: 1500.0, ID: 2},
		{Owner: "Charlie", Balance: 2000.0, ID: 3},
	}

	// Build map FROM the slice — more idiomatic Go
	accountMap := make(map[int]BankAccount)
	for _, acc := range accounts {
		accountMap[acc.ID] = acc
	}

	//Looping Maps - like foreach - and filtering accounts with balance > 500
	for id, account := range accountMap {
		if account.Balance > 500 {
			fmt.Printf("ID: %d, Owner: %s, Balance: %.2f\n", id, account.Owner, account.Balance)
		}
	}

	defer fmt.Println("Program finished") // runs last, guaranteed

}
