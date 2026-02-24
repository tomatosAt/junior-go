package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/tomatosAt/junior-go/util"
)

func (h *Handler) CheckHandler(ctx *fiber.Ctx) error {
	return util.HttpSuccess(ctx, 200, "Check Handler")
}
