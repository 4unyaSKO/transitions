Проект. Модуль 2 — Система денежных переводов v2

Часть 2 учебного проекта на Go: добавление транзакций и последовательной обработки очереди. В корне ветки находятся go.mod и main.go.

Что реализовано

• Всё из ветки v1 (User, validateAmount, Deposit, Withdraw на указателе *User).
• Структура Transaction с полями FromID, ToID и Amount.
• Структура PaymentSystem с картой пользователей Users (map[string]*User) и очередью TransactionQueue ([]Transaction).
• Методы AddUser и AddTransaction для добавления пользователей и транзакций в систему.
• Метод ProcessingTransactions: проверяет наличие ToID и FromID, списывает средства через Withdraw и только при успехе зачисляет их через Deposit.
• Последовательная обработка очереди транзакций в main через цикл for.

Запуск

bash
git switch v2
go run main.go
