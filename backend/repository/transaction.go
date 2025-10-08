package repository

type Transaction struct {
	TransactionId int     `db:"transaction_id"`
	Amount        float64 `db:"amount"`
	Date          string  `db:"date"`         
	Type          string  `db:"type"`          
	Category      string  `db:"category"`
	Description   string  `db:"description"`
	RoundId       int     `db:"round_id"`  
}


type TransactionRepository interface {
	CreateTransaction(Transaction) (*Transaction, error)
	GetTransactionByRoundId(int) ([]Transaction, error)
}