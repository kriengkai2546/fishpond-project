package repository

import "database/sql"

type transactionRepositoryDB struct {
	db *sql.DB
}

func NewTransactionRepositoryDB(db *sql.DB) TransactionRepository {
	return transactionRepositoryDB{db: db}
}

func (r transactionRepositoryDB) CreateTransaction(transaction Transaction) (*Transaction, error) {
	query := `
		INSERT INTO transactions (amount, date, type, category, description, round_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING transaction_id;
	`

	var transactionId int
	err := r.db.QueryRow(query,
		transaction.Amount,
		transaction.Date,
		transaction.Type,
		transaction.Category,
		transaction.Description,
		transaction.RoundId,
	).Scan(&transactionId)

	if err != nil {
		return nil, err
	}

	transaction.TransactionId = transactionId
	return &transaction, nil
}

func (r transactionRepositoryDB) GetTransactionByRoundId(roundId int) ([]Transaction, error) {
	query := `
		SELECT transaction_id, amount, date, type, category, description, round_id
		FROM transactions
		WHERE round_id = $1
	`

	rows, err := r.db.Query(query, roundId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction

	for rows.Next() {
		var transaction Transaction
		err := rows.Scan(
			&transaction.TransactionId,
			&transaction.Amount,
			&transaction.Date,
			&transaction.Type,
			&transaction.Category,
			&transaction.Description,
			&transaction.RoundId,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}


