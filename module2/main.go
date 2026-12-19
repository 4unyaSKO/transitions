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

func validateAmount(amount float64) error {
	if amount <= 0 || amount-amount != 0 {
		return fmt.Errorf("invalid amount")
	}
	return nil
}

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if err := validateAmount(amount); err != nil {
		return err
	}
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if err := validateAmount(amount); err != nil {
		return err
	}
	if u.Balance < amount {
		return fmt.Errorf("insufficient balance")
	}
	u.Balance -= amount
	return nil
}

func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	toUser, ok := ps.Users[t.ToID]
	if !ok {
		return fmt.Errorf("user ToID not found")
	}

	fromUser, ok := ps.Users[t.FromID]
	if !ok {
		return fmt.Errorf("user FromID not found")
	}

	if err := fromUser.Withdraw(t.Amount); err != nil {
		return err
	}

	return toUser.Deposit(t.Amount)
}

func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for t := range ch {
		if err := ps.ProcessingTransactions(t); err != nil {
			fmt.Println("error:", err)
		}
	}
}

func main() {
	ps := &PaymentSystem{
		Users: make(map[string]*User),
	}

	fmt.Println("Создаю UserID: 1 с балансом 1000")
	user1 := &User{ID: "1", Name: "User1", Balance: 1000}

	fmt.Println("Создаю UserID: 2 с балансом 500")
	user2 := &User{ID: "2", Name: "User2", Balance: 500}

	ps.AddUser(user1)
	ps.AddUser(user2)

	fmt.Println("Перевожу с UserID: 1 на UserID: 2 сумму в размере 200")
	fmt.Println("Перевожу с UserID: 2 на UserID: 1 сумму в размере 50")

	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})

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

	fmt.Println("Итого")
	fmt.Println("У первого пользователя должно получиться 850")
	fmt.Println("У второго пользователя должно получиться 650")
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user1.ID, user1.Name, user1.Balance)
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user2.ID, user2.Name, user2.Balance)
}
