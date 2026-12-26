package main

import "fmt"

type User struct {
	ID      string
	Name    string
	Balance float64
}

func validateAmount(amount float64) error {
	if amount <= 0 || amount-amount != 0 {
		return fmt.Errorf("invalid amount")
	}
	return nil
}

func (u *User) Deposit(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	if u.Balance < amount {
		return fmt.Errorf("insufficient balance")
	}
	u.Balance -= amount
	return nil
}

func main() {
	fmt.Println("Создаю UserID: 1 с балансом 1000")
	user1 := &User{ID: "1", Name: "User1", Balance: 1000}

	fmt.Println("Создаю UserID: 2 с балансом 500")
	user2 := &User{ID: "2", Name: "User2", Balance: 500}

	fmt.Println("Пополняю UserID: 1 на сумму в размере 200")
	if err := user1.Deposit(200); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user1.ID, user1.Name, user1.Balance)

	fmt.Println("Пополняю UserID: 2 на сумму в размере 50")
	if err := user2.Deposit(50); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user2.ID, user2.Name, user2.Balance)

	fmt.Println("Снимаю с UserID: 1 сумму в размере 350")
	if err := user1.Withdraw(350); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user1.ID, user1.Name, user1.Balance)

	fmt.Println("Снимаю с UserID: 2 сумму в размере 100")
	if err := user2.Withdraw(100); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Printf("UserID: %s, Name: %s, Balance: %.0f\n", user2.ID, user2.Name, user2.Balance)

	fmt.Println("Итого")
	fmt.Printf("У первого пользователя должно получиться %.0f\n", user1.Balance)
	fmt.Printf("У второго пользователя должно получиться %.0f\n", user2.Balance)
}
