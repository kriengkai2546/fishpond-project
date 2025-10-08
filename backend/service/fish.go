package service

type FishRequest struct {
	Specie string `json:"specie"`
	StartDate string `json:"start_date"`
	Age int `json:"age"`
	Size float64 `json:"size"`
	OverallHealth string `json:"overall_health"`
}

type FishResponse struct {
	FishId int `json:"fish_id"`
	Specie string `json:"specie"`
	StartDate string `json:"start_date"`
	Age int `json:"age"`
	Size float64 `json:"size"`
	OverallHealth string `json:"overall_health"`
	PondId int `json:"pond_id"`
}

type FishService interface {
	CreateFish(FishRequest,int) (*FishResponse,error)
	GetFishes() ([]FishResponse, error)
	GetFishesByPondId(int) ([]FishResponse, error)
}