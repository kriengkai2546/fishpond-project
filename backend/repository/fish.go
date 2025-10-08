package repository

type Fish struct {
	FishId int `db:"fish_id"`
	Specie string `db:"specie"`
	StartDate string `db:"start_date"`
	Age int `db:"age"`
	Size float64 `db:"size"`
	OverallHealth string `db:"overall_health"`
	PondId int `db:"pond_id"`
}

type FishRepository interface {
	CreateFish(Fish, int) (*Fish, error)
	GetFishes() ([]Fish, error)
	GetFishesByPondId(int) ([]Fish, error)
}