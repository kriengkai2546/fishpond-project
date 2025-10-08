package repository

type Round struct {
	RoundId int `db:"round_id"`
	StartDate string `db:"start_date"`
	EndDate string `db:"end_date"`
}

type RoundRepository interface {
	CreateRound(Round) (*Round,error)
	GetAllRounds() ([]Round, error)
	GetRoundById(int) (*Round, error)
	DeleteRoundById(int) (error)
}