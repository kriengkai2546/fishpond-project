package service

import (
	"backend/errs"
	"backend/repository"
)

type fishService struct {
	fishRepo repository.FishRepository
}

func NewFishService(fishRepo repository.FishRepository) FishService {
	return fishService{fishRepo: fishRepo}
}

func (s fishService) CreateFish(request FishRequest, pondId int) (*FishResponse, error) {
	fish := repository.Fish{
		Specie: request.Specie,
		StartDate: request.StartDate,
		Age: request.Age,
		Size: request.Size,
		OverallHealth: request.OverallHealth,
	}

	newFish,err := s.fishRepo.CreateFish(fish,pondId)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := FishResponse{
		FishId: newFish.FishId,
		Specie: newFish.Specie,
		StartDate: newFish.StartDate,
		Age: newFish.Age,
		Size: newFish.Size,
		PondId: newFish.PondId,
	}
	return &response, nil
}

func (s fishService) GetFishes() ([]FishResponse, error) {
	fishes,err := s.fishRepo.GetFishes()
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := []FishResponse{}
	for _,fish := range fishes {
		FishResponse := FishResponse{
			FishId: fish.FishId,
			Specie: fish.Specie,
			StartDate: fish.StartDate,
			OverallHealth: fish.OverallHealth,
			Age: fish.Age,
			Size: fish.Size,
			PondId: fish.PondId,
		}

		response = append(response, FishResponse)
	}
	return response,nil
}

func (s fishService) GetFishesByPondId(id int) ([]FishResponse, error) {
	fishes, err := s.fishRepo.GetFishesByPondId(id)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := []FishResponse{}
	for _, fish := range fishes {
		FishResponse := FishResponse{
			FishId:      fish.FishId,
			Specie:      fish.Specie,
			StartDate:   fish.StartDate,
			OverallHealth: fish.OverallHealth,
			Age:         fish.Age,
			Size:        fish.Size,
			PondId:      fish.PondId,
		}

		response = append(response, FishResponse)
	}
	return response, nil
}

