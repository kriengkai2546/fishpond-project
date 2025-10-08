package service

import (
	"backend/errs"
	"backend/repository"
)

type pondService struct {
	pondRepo repository.PondRepository
}

func NewPondService(pondRepo repository.PondRepository) PondService {
	return pondService{pondRepo: pondRepo}
}

func (s pondService) CreatePond(request PondRequest) (*PondResponse, error) {
	pond := repository.Pond{
		Size: request.Size,
	}

	newPond, err := s.pondRepo.CreatePond(pond)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := PondResponse{
		PondId:    newPond.PondId,
		Size:      newPond.Size,
		Status:    newPond.Status,
		CreatedAt: newPond.CreatedAt,
		RoundId:   newPond.RoundId,
	}

	return &response, nil
}

func (s pondService) GetALLPonds() ([]PondResponse, error) {
	ponds, err := s.pondRepo.GetALLPonds()
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := []PondResponse{}

	for _, pond := range ponds {
		PondResponse := PondResponse{
			PondId:    pond.PondId,
			Size:      pond.Size,
			Status:    pond.Status,
			CreatedAt: pond.CreatedAt,
			RoundId:   pond.RoundId,
		}

		response = append(response, PondResponse)
	}
	return response, nil
}

func (s pondService) GetPondById(id int) (*PondResponse, error) {

	pond, err := s.pondRepo.GetPondById(id)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	pondResponse := PondResponse{
		PondId:    pond.PondId,
		Size:      pond.Size,
		Status:    pond.Status,
		CreatedAt: pond.CreatedAt,
		RoundId:   pond.RoundId,
	}

	return &pondResponse, nil
}

func (s pondService) EditPondByRoundId(pondId int, roundId int) (*PondResponse, error) {
	updatedPond, err := s.pondRepo.EditPondByRoundId(pondId, roundId)
	if err != nil {
		return nil, err
	}

	response := &PondResponse{
		PondId:    updatedPond.PondId,
		Size:      updatedPond.Size,
		Status:    updatedPond.Status,
		CreatedAt: updatedPond.CreatedAt,
		RoundId:   updatedPond.RoundId,
	}

	return response, nil
}

func (s pondService) DeletePondById(id int) error {
	err := s.pondRepo.DeletePondById(id)
	if err != nil {
		return err
	}
	return nil
}

