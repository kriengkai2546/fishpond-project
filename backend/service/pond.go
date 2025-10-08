package service

import (
	"github.com/guregu/null"
)

type PondRequest struct {
	Size float64 `json:"size"`
}

type PondResponse struct {
	PondId    int      `json:"pond_id"`
	Size      float64  `json:"size"`
	Status    string   `json:"status"`
	CreatedAt string   `json:"created_at"`
	RoundId   null.Int `json:"round_id"`
}

type PondService interface {
	CreatePond(PondRequest) (*PondResponse, error)
	GetALLPonds() ([]PondResponse, error)
	GetPondById(int) (*PondResponse,error)
	EditPondByRoundId(int, int) (*PondResponse, error)
	DeletePondById(int) (error)
}
