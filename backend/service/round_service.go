package service

import (
	"backend/errs"
	"backend/repository"
)

type roundService struct {
	roundRepo repository.RoundRepository
}

func NewRoundService(roundRepo repository.RoundRepository) RoundService {
	return roundService{roundRepo: roundRepo}
}

func (s roundService) NewRound(request RoundRequest) (*RoundResponse, error) {
	round := repository.Round{
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
	}

	newRound, err := s.roundRepo.CreateRound(round)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := RoundResponse{
		RoundId:   newRound.RoundId,
		StartDate: newRound.StartDate,
		EndDate:   newRound.EndDate,
	}

	return &response, nil
}

func (s roundService) GetAllRounds() ([]RoundResponse, error) {
	roundsResponse := []RoundResponse{}

	rounds,err := s.roundRepo.GetAllRounds()
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	for _,round := range rounds {
		roundResponse := RoundResponse{
			RoundId: round.RoundId,
			StartDate: round.StartDate,
			EndDate: round.EndDate,
		}

		roundsResponse = append(roundsResponse,roundResponse)
	}

	return roundsResponse,nil
}

func (r roundService) GetRoundById(id int) (*RoundResponse, error) {
	round,err := r.roundRepo.GetRoundById(id)
	
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	response := RoundResponse{
		RoundId: round.RoundId,
		StartDate: round.StartDate,
		EndDate: round.EndDate,
	}
	return &response, nil
}

func (s roundService) DeleteRoundById(id int) error {
	// ตรวจสอบว่ารอบนี้มีอยู่จริงหรือไม่ (ถ้าต้องการ validation เพิ่มเติม)
	_, err := s.roundRepo.GetRoundById(id)
	if err != nil {
		return err
	}

	// ลบรอบโดยใช้ repository
	err = s.roundRepo.DeleteRoundById(id)
	if err != nil {
		return err
	}

	return nil
}

