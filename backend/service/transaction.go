package service

type TransactionRequest struct {
	Amount        float64 `json:"amount"`
	Date          string  `json:"date"`         
	Type          string  `json:"type"`          
	Category      string  `json:"category"`
	Description   string  `json:"description"`
}

type TransactionResponse struct {
	TransactionId int     `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Date          string  `json:"date"`
	Type          string  `json:"type"`
	Category      string  `json:"category"`
	Description   string  `json:"description"`
	RoundId       int     `json:"round_id"`
}


type TransactionService interface {
	CreateTransaction(TransactionRequest,int) (*TransactionResponse, error)
	GetTransactionByRoundId(int) ([]TransactionResponse, error)
}