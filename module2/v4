package main

import (
	"fmt"
	"sync"
)

type User struct {
	ID      string
	Name    string
	Balance float64
	mu      sync.Mutex
}

func (u *User) Deposit(amount float64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.Balance += amount
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.Balance < amount {
		return fmt.Errorf("insufficient funds")
	}
	u.Balance -= amount
	return nil
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func (ps *PaymentSystem) AddUser(u *User) {
	if ps.Users == nil {
		ps.Users = make(map[string]*User)
	}
	ps.Users[u.ID] = u
}

func (ps *PaymentSystem) AddTransaction(t Transaction) {
	ps.TransactionQueue = append(ps.TransactionQueue, t)
}

func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	fromUser, ok := ps.Users[t.FromID]
	if !ok {
		return fmt.Errorf("sender user not found")
	}

	toUser, ok := ps.Users[t.ToID]
	if !ok {
		return fmt.Errorf("recipient user not found")
	}

	if err := fromUser.Withdraw(t.Amount); err != nil {
		return err
	}

	toUser.Deposit(t.Amount)
	return nil
}

func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for t := range ch {
		if err := ps.ProcessingTransactions(t); err != nil {
			fmt.Printf("Transaction error (%s -> %s, %.2f): %v\n", t.FromID, t.ToID, t.Amount, err)
		}
	}
}

func main() {
	ps := &PaymentSystem{
		Users: make(map[string]*User),
	}

	user1 := &User{ID: "1", Name: "User1", Balance: 1000}
	user2 := &User{ID: "2", Name: "User2", Balance: 500}

	ps.AddUser(user1)
	ps.AddUser(user2)

	for i := 0; i < 50; i++ {
		ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 10})
		ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 5})
	}

	ch := make(chan Transaction, len(ps.TransactionQueue))
	var wg sync.WaitGroup

	workersCount := 3
	for i := 0; i < workersCount; i++ {
		wg.Add(1)
		go ps.Worker(ch, &wg)
	}

	for _, t := range ps.TransactionQueue {
		ch <- t
	}
	close(ch)

	wg.Wait()

	fmt.Printf("Итоговый баланс User 1: %.2f\n", user1.Balance)
	fmt.Printf("Итоговый баланс User 2: %.2f\n", user2.Balance)
}
