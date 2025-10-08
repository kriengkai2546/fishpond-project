package db

import (
	"database/sql"
)

func Migrate(db *sql.DB) {
	createRoundTable := `
		CREATE TABLE IF NOT EXISTS rounds (
			round_id SERIAL PRIMARY KEY,
			start_date DATE NOT NULL,
			end_date DATE NOT NULL
		)`
	db.Exec(createRoundTable)

	createPondTable := `
		CREATE TABLE IF NOT EXISTS ponds (
			pond_id SERIAL PRIMARY KEY,
			size FLOAT ,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			round_id INT,
			CONSTRAINT fk_round
				FOREIGN KEY (round_id)
				REFERENCES rounds (round_id)
				ON DELETE SET NULL
		)`
	db.Exec(createPondTable)

	createFishTable := `
		CREATE TABLE IF NOT EXISTS fishes (
    fish_id SERIAL PRIMARY KEY,           
    specie VARCHAR(50) NOT NULL,           
    start_date DATE NOT NULL,            
    age INT,                            
    size FLOAT,                           
    overall_health VARCHAR(50),           
    pond_id INT,                           
    CONSTRAINT fk_pond
        FOREIGN KEY (pond_id)
        REFERENCES ponds (pond_id)
        ON DELETE CASCADE
	)
	`
	db.Exec(createFishTable)

	createTransactionTable := `
		CREATE TABLE transactions (
    transaction_id SERIAL PRIMARY KEY,
    amount FLOAT,
    date DATE,
    type VARCHAR(50), 
    category VARCHAR(255), 
    description TEXT,
    round_id INT,
    FOREIGN KEY (round_id) 
		REFERENCES rounds(round_id) 
	)
	`
	db.Exec(createTransactionTable)
}
