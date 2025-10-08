package handler

import (
	"backend/errs"
	"backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type roundHandler struct {
	roundSrv service.RoundService
}

func NewRoundHandler(roundSrv service.RoundService) roundHandler {
	return roundHandler{roundSrv: roundSrv}
}

func (h roundHandler) NewRound(c *fiber.Ctx) error {
	request := service.RoundRequest{}
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request format",
		})
	}

	response, err := h.roundSrv.NewRound(request)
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

	return c.Status(fiber.StatusOK).JSON(response)
}

func (h roundHandler) GetAllRounds(c *fiber.Ctx) error {
	response, err := h.roundSrv.GetAllRounds()
	if err != nil {
		appErr,ok := err.(errs.AppError)
		if ok {
			return c.Status(appErr.Code).JSON(fiber.Map{
				"message": appErr.Message,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func (h roundHandler) GetRoundById(c *fiber.Ctx) error {
	paramId := c.Params("round_id")
	id,err := strconv.Atoi(paramId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid round ID",
		})
	}
	response, err := h.roundSrv.GetRoundById(id)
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

	return c.Status(fiber.StatusOK).JSON(response)
}

func (h roundHandler) DeleteRoundById(c *fiber.Ctx) error {
	// ดึง round_id จาก URL param
	idParam := c.Params("round_id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid round_id",
		})
	}

	// เรียกใช้ service เพื่อลบรอบ
	err = h.roundSrv.DeleteRoundById(id)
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

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "ลบรอบสำเร็จ",
	})
}
