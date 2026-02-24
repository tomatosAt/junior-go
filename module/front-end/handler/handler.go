package handler

import (
	"github.com/tomatosAt/junior-go/module/front-end/ports"
	s "github.com/tomatosAt/junior-go/module/front-end/service"
)

type Handler struct {
	svc ports.Service
}

func NewHandler(svc *s.Service) *Handler {
	return &Handler{
		svc: svc,
	}
}
