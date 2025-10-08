package service

import (
	"backend/errs"
	"backend/repository"
)

type transactionService struct {
	transactionRepo repository.TransactionRepository
}

func NewTransactionService(transactionRepo repository.TransactionRepository) TransactionService {
	return transactionService{transactionRepo: transactionRepo}
}

func (s transactionService) CreateTransaction(request TransactionRequest, roundId int) (*TransactionResponse, error) {
	// สร้าง struct Transaction โดยใช้ข้อมูลจาก request และ roundId
	transaction := repository.Transaction{
		Amount:      request.Amount,
		Date:        request.Date,
		Type:        request.Type,
		Category:    request.Category,
		Description: request.Description,
		RoundId:     roundId, // เพิ่ม roundId ที่รับมาจาก parameter
	}

	// สร้างธุรกรรมใหม่ในฐานข้อมูล
	newTransaction, err := s.transactionRepo.CreateTransaction(transaction)
	if err != nil {
		return nil, errs.NewUnExpectedError() // ถ้ามีข้อผิดพลาดในการสร้างธุรกรรม
	}

	// สร้าง TransactionResponse เพื่อนำไปส่งกลับให้ client
	response := TransactionResponse{
		TransactionId: newTransaction.TransactionId,
		Amount:        newTransaction.Amount,
		Date:          newTransaction.Date,
		Type:          newTransaction.Type,
		Category:      newTransaction.Category,
		Description:   newTransaction.Description,
		RoundId:       newTransaction.RoundId, // เพิ่ม roundId ใน response
	}

	return &response, nil
}

func (s transactionService) GetTransactionByRoundId(roundId int) ([]TransactionResponse, error) {
	transactions, err := s.transactionRepo.GetTransactionByRoundId(roundId)
	if err != nil {
		return nil, errs.NewUnExpectedError()
	}

	var responses []TransactionResponse
	for _, transaction := range transactions {
		response := TransactionResponse{
			TransactionId: transaction.TransactionId,
			Amount:        transaction.Amount,
			Date:          transaction.Date,
			Type:          transaction.Type,
			Category:      transaction.Category,
			Description:   transaction.Description,
			RoundId:       transaction.RoundId, 
		}
		responses = append(responses, response)
	}

	return responses, nil
}

