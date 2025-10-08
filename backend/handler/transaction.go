package handler

import (
	"backend/errs"
	"backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type transactionHandler struct {
	transactionSrv service.TransactionService
}

func NewTransactionHandler(transactionSrv service.TransactionService) transactionHandler {
	return transactionHandler{transactionSrv: transactionSrv}
}

func (h transactionHandler) CreateTransaction(c *fiber.Ctx) error {
	// รับข้อมูล transaction request จาก body
	request := service.TransactionRequest{}
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request format",
		})
	}

	// ดึง round_id จาก URL parameter
	roundId := c.Params("round_id")

	// แปลง round_id เป็น int
	roundIdInt, err := strconv.Atoi(roundId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid round_id",
		})
	}

	// Validate fields (ตัวอย่างเบื้องต้น)
	if request.Amount == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "amount is required and must be greater than 0",
		})
	}
	if request.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "type is required",
		})
	}

	// เรียกใช้ service เพื่อสร้าง transaction พร้อม roundId
	response, err := h.transactionSrv.CreateTransaction(request, roundIdInt)
	if err != nil {
		appErr, ok := err.(errs.AppError)
		if ok {
			return c.Status(appErr.Code).JSON(fiber.Map{
				"message": appErr.Message,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "internal server error",
		})
	}

	// ส่ง response กลับไปยัง client
	return c.Status(fiber.StatusOK).JSON(response)
}

func (h transactionHandler) GetTransactionByRoundId(c *fiber.Ctx) error {
	// ดึง round_id จาก URL parameter
	roundId := c.Params("round_id")

	// แปลง round_id เป็น int
	roundIdInt, err := strconv.Atoi(roundId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid round_id",
		})
	}

	// เรียกใช้ service เพื่อดึงข้อมูล transactions
	responses, err := h.transactionSrv.GetTransactionByRoundId(roundIdInt)
	if err != nil {
		appErr, ok := err.(errs.AppError)
		if ok {
			return c.Status(appErr.Code).JSON(fiber.Map{
				"message": appErr.Message,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "internal server error",
		})
	}

	// ส่ง response กลับไปยัง client
	return c.Status(fiber.StatusOK).JSON(responses)
}


