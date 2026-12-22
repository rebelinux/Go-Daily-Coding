package main

import "fmt"

type Account struct {
	AccountNumber string
	Balance       float64
	OwnerName     string
}

type SavingAccount struct {
	Account
	InterestRate float64
}

func (acc *Account) Deposit(amount float64) error {
	if amount == 0 {
		return fmt.Errorf("Desposits amount must be greater than 0!")
	}
	acc.Balance += amount
	return nil
}

func (acc *Account) Withdraw(amount float64) error {
	if amount == 0 {
		return fmt.Errorf("Withdraws amount must be greater than 0!")
	} else if acc.Balance == 0 {
		return fmt.Errorf("Accound balance dont have enough funds!")
	}
	acc.Balance -= amount
	return nil
}

func (acc *Account) GetBalance() float64 {
	return acc.Balance

}

func (acc *Account) String() string {
	return fmt.Sprintf("Account: [%s], Owner: [%s], Balance: [%.2f]\n", acc.AccountNumber, acc.OwnerName, acc.Balance)
}

func (sa *SavingAccount) AddInterest() {
	interest := sa.Balance * sa.InterestRate
	fmt.Printf("Adding interest $%.2f to saving account %s. \n", interest, sa.AccountNumber)
	sa.Deposit(interest)
}

func main() {

	user := SavingAccount{
		Account: Account{
			AccountNumber: "SAV001",
			Balance:       0,
			OwnerName:     "Jonathan Colon",
		},
		InterestRate: 0.05,
	}

	user.GetBalance()

	err := user.Deposit(200)

	if err != nil {
		fmt.Printf("Unable to deposit to account #%s", user.AccountNumber)
	} else {
		fmt.Printf("Successfully deposit to account #%s, Current balance: %.2f\n", user.AccountNumber, user.Balance)
	}

	fmt.Println(user.Account.String())
	user.AddInterest()
	fmt.Println(user.Account.String())
}
