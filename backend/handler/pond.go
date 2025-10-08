package handler

import (
	"backend/errs"
	"backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type pondHandler struct {
	pondSrv service.PondService
}

func NewPondHandler(pondSrv service.PondService) pondHandler {
	return pondHandler{pondSrv: pondSrv}
}

func (h pondHandler) CreatePond(c *fiber.Ctx) error {
	request := service.PondRequest{}
	err := c.BodyParser(&request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request format",
		})
	}

	if request.Size == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "size is required and must be greater than 0",
		})
	}

	response, err := h.pondSrv.CreatePond(request)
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

func (h pondHandler) GetALLPonds(c *fiber.Ctx) error {
	response, err := h.pondSrv.GetALLPonds()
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

func (h pondHandler) GetPondById(c *fiber.Ctx) error {
	pondId := c.Params("pond_id")
	id, err := strconv.Atoi(pondId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid pond ID",
		})
	}
	response, err := h.pondSrv.GetPondById(id)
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

func (h pondHandler) EditPondByRoundId(c *fiber.Ctx) error {
	// รับค่า pondId จาก URL params และ roundId จาก body request
	pondId, err := strconv.Atoi(c.Params("pond_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid pondId",
		})
	}

	// รับข้อมูล roundId จาก body
	var request struct {
		RoundId int `json:"roundId"`
	}

	err = c.BodyParser(&request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request format",
		})
	}

	// ตรวจสอบว่า roundId เป็นค่าที่ถูกต้อง
	if request.RoundId == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "roundId is required and must be greater than 0",
		})
	}

	// เรียกใช้ service เพื่อแก้ไข Pond โดยใช้ pondId และ roundId
	response, err := h.pondSrv.EditPondByRoundId(pondId, request.RoundId)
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

func (h pondHandler) DeletePondById(c *fiber.Ctx) error {
	idParam := c.Params("pond_id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "รหัสบ่อไม่ถูกต้อง",
		})
	}

	err = h.pondSrv.DeletePondById(id)
	if err != nil {
		appErr, ok := err.(errs.AppError)
		if ok {
			return c.Status(appErr.Code).JSON(fiber.Map{
				"message": appErr.Message,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "เกิดข้อผิดพลาดภายในเซิร์ฟเวอร์",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "ลบบ่อเรียบร้อยแล้ว",
	})
}



