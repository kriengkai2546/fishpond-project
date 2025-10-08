package repository

import "github.com/guregu/null"

type Pond struct {
	PondId    int      `db:"pond_id"`
	Size      float64  `db:"size"`
	Status    string   `db:"status"`
	CreatedAt string   `db:"created_at"`
	RoundId   null.Int `db:"round_id"`
}

type PondRepository interface {
	CreatePond(Pond) (*Pond, error)
	GetALLPonds() ([]Pond, error)
	GetPondById(int) (*Pond, error)
	EditPondByRoundId(int, int) (*Pond,error)
	DeletePondById(int) (error)
}
