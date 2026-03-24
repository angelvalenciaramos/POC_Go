type BankAccount struct{
	Owner string
	Balance float64
	ID int
}


//Slices
accounts := []BankAccount{
	{Owner: "Alice", Balance: 1000.0, ID: 1},
	{Owner: "Bob", Balance: 1500.0, ID: 2},
	{Owner: "Charlie", Balance: 2000.0, ID: 3},
}

//Maps
accountMap := map[int]BankAccount{
	ID: {Owner: "Alice", Balance: 1000.0, ID: 1},
	ID: {Owner: "Bob", Balance: 1500.0, ID: 2},
	ID: {Owner: "Charlie", Balance: 2000.0, ID: 3},
}	

//Looping Maps - like foreach
for id, account := range accountMap {
	if account.Balance > 500 {
		fmt.Printf("ID: %d, Owner: %s, Balance: %.2f\n", id, account.Owner, account.Balance)
	}
}