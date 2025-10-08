package service

type RoundRequest struct {
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
}

type RoundResponse struct {
	RoundId int `json:"round_id"`
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
}

type RoundService interface {
	NewRound(RoundRequest) (*RoundResponse, error)
	GetAllRounds() ([]RoundResponse, error) 
	GetRoundById(int) (*RoundResponse, error)
	DeleteRoundById(int) (error)
}