package repository

import (
	"database/sql"
)

type roundRepositoryDB struct {
	db *sql.DB
}

func NewRoundRepositoryDB(db *sql.DB) RoundRepository {
	return roundRepositoryDB{db: db}
}

func (r roundRepositoryDB) CreateRound(round Round) (*Round, error) {
	query := `
		INSERT INTO rounds (start_date, end_date)
		VALUES ($1, $2)
		RETURNING round_id;
		`

		var roundId int
		err := r.db.QueryRow(query, round.StartDate, round.EndDate).Scan(&roundId)
		if err != nil {
			return nil, err
		}
	
		round.RoundId = roundId
		return &round, nil
}

func (r roundRepositoryDB) GetAllRounds() ([]Round, error) {
	rounds := []Round{}
	query := `SELECT round_id, start_date, end_date
	FROM rounds;`
	rows,err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		round := Round{}
		err := rows.Scan(&round.RoundId, &round.StartDate, &round.EndDate)

		if err != nil {
			return nil, err
		}

		rounds = append(rounds, round)
	}


	return rounds,nil
}

func (r roundRepositoryDB) GetRoundById(id int) (*Round, error) {
	query := `SELECT round_id, start_date, end_date FROM public.rounds WHERE round_id = $1;`
	row := r.db.QueryRow(query, id)
	round := Round{}
	err := row.Scan(&round.RoundId, &round.StartDate, &round.EndDate)
	if err != nil {
		return nil, err
	}
	return &round,nil
}

func (r roundRepositoryDB) DeleteRoundById(id int) error {
	query := `DELETE FROM rounds WHERE round_id = $1`

	_, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}
