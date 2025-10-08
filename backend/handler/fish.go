package handler

import (
	"backend/errs"
	"backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type fishHandler struct {
	fishSrv service.FishService
}

func NewFishHandler(fishSrv service.FishService) fishHandler {
	return fishHandler{fishSrv: fishSrv}
}

func (s fishHandler) CreateFish(c *fiber.Ctx) error {
	request := service.FishRequest{}
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request format",
		})
	}

	pondIdStr := c.Params("pond_id")
	pondId, err := strconv.Atoi(pondIdStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request pond_id format",
		})
	}

	response, err := s.fishSrv.CreateFish(request, pondId)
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

func (h fishHandler) GetFishes(c *fiber.Ctx) error {
	response,err := h.fishSrv.GetFishes()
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

func (h fishHandler) GetFishesByPondId(c *fiber.Ctx) error {
	// ดึง pond_id จาก URL params
	pondId := c.Params("pond_id")

	// แปลง pond_id เป็น int
	id, err := strconv.Atoi(pondId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid pond_id, must be a number",
		})
	}

	// เรียก service เพื่อดึงข้อมูลปลาตาม pond_id
	response, err := h.fishSrv.GetFishesByPondId(id)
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

	// ส่งผลลัพธ์กลับไปเป็น JSON
	return c.Status(fiber.StatusOK).JSON(response)
}

