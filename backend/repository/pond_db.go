package repository

import "database/sql"

type pondRepositoryDB struct {
	db *sql.DB
}

func NewPondRepositoryDB(db *sql.DB) PondRepository {
	return pondRepositoryDB{db: db}
}

func (r pondRepositoryDB) CreatePond(pond Pond) (*Pond, error) {
	query := `
		INSERT INTO ponds (size)
		VALUES ( $1)
		RETURNING pond_id, created_at, status
	`
	err := r.db.QueryRow(query, pond.Size).Scan(&pond.PondId, &pond.CreatedAt, &pond.Status)
	if err != nil {
		return nil, err
	}
	return &pond, nil
} 

func (r pondRepositoryDB) GetALLPonds() ([]Pond, error) {
	query := `
		SELECT pond_id, size, status, created_at, round_id
		FROM ponds
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil,err
	}

	ponds := []Pond{}

	for rows.Next() {
		pond := Pond{}
		err := rows.Scan(&pond.PondId, &pond.Size, &pond.Status, &pond.CreatedAt, &pond.RoundId)

		if err != nil {
			return nil, err
		}

		ponds = append(ponds, pond)
	}
	return ponds,nil
}

func (r pondRepositoryDB) GetPondById(id int) (*Pond, error) {
	query := `
		SELECT pond_id, size, status, created_at, round_id
		FROM ponds 
		WHERE pond_id = $1
	`
	row := r.db.QueryRow(query,id)
	pond := Pond{}
	err := row.Scan(&pond.PondId, &pond.Size, &pond.Status, &pond.CreatedAt, &pond.RoundId)
	if err != nil {
		return nil, err
	}

	return &pond,nil
}

func (r pondRepositoryDB) EditPondByRoundId(pondId int, roundId int) (*Pond, error) {
	query := `
		UPDATE ponds
		SET round_id = $1
		WHERE pond_id = $2
		RETURNING pond_id, size, status, created_at, round_id
	`

	var updatedPond Pond
	err := r.db.QueryRow(query, roundId, pondId).Scan(
		&updatedPond.PondId,
		&updatedPond.Size,
		&updatedPond.Status,
		&updatedPond.CreatedAt,
		&updatedPond.RoundId,
	)
	if err != nil {
		return nil, err
	}

	return &updatedPond, nil
}

func (r pondRepositoryDB) DeletePondById(id int) error {
	query := "DELETE FROM ponds WHERE pond_id = $1"

	_, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}


