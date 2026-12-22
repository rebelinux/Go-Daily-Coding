package main

import (
	"fmt"
	"sync"
	"time"
)

type BankAccount struct {
	balance int
	mutex   sync.Mutex
}

func (a *BankAccount) Deposit(amount int) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.balance += amount

	fmt.Println("Deposit: ", amount)
}

func (a *BankAccount) Withdraw(amount int) {
	if amount > a.balance {
		fmt.Printf("Cant withdraw %d from account. Low balance", amount)
		return
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.balance -= amount

	fmt.Println("Withdraw: ", amount)
}

func (a *BankAccount) GetBalance() int {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.balance
}

func main() {

	var wg sync.WaitGroup

	BA := BankAccount{
		balance: 100,
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(amount int) {
			defer wg.Done()

			time.Sleep(time.Duration(amount) * time.Millisecond)
			BA.Deposit(amount)
		}(i + 1)
	}

	wg.Wait()
	fmt.Println(BA.GetBalance())

}
