package repository

import (
	"database/sql"
)

type fishRepositoryDB struct {
	db *sql.DB
}

func NewFishRepositoryDB(db *sql.DB) FishRepository {
	return fishRepositoryDB{db: db}
}

func (r fishRepositoryDB) CreateFish(fish Fish, pondId int) (*Fish, error) {
	query := `
		INSERT INTO fishes (specie, age, size, overall_health, start_date, pond_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING fish_id, pond_id;
	`

	err := r.db.QueryRow(query, fish.Specie, fish.Age, fish.Size, fish.OverallHealth, fish.StartDate, pondId).Scan(&fish.FishId, &fish.PondId)
	if err != nil {
		return nil, err
	}
	return &fish, nil
}

func (r fishRepositoryDB) GetFishes() ([]Fish, error) {
	query := `
		SELECT fish_id, specie, start_date, age, size, overall_health, pond_id
		FROM fishes;
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	fishes := []Fish{}
	for rows.Next() {
		fish := Fish{}
		err := rows.Scan(&fish.FishId, &fish.Specie, &fish.StartDate, &fish.Age, &fish.Size, &fish.OverallHealth, &fish.PondId)
		if err != nil {
			return nil, err
		}

		fishes = append(fishes, fish)
	}

	return fishes, nil
}

func (r fishRepositoryDB) GetFishesByPondId(id int) ([]Fish, error) {
	query := `
		SELECT fish_id, specie, start_date, age, size, overall_health, pond_id
		FROM fishes
		WHERE pond_id = $1;
	`
	rows, err := r.db.Query(query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fishes := []Fish{}
	for rows.Next() {
		fish := Fish{}
		err := rows.Scan(&fish.FishId, &fish.Specie, &fish.StartDate, &fish.Age, &fish.Size, &fish.OverallHealth, &fish.PondId)
		if err != nil {
			return nil, err
		}
		fishes = append(fishes, fish)
	}

	return fishes, nil
}
