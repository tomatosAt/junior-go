package services

import (
	"github.com/tomatosAt/junior-go/module/front-end/repositories"
	"github.com/tomatosAt/junior-go/module/front-end/ports"
)

type Service struct {
	repo ports.Repository
}

func New(repo *repositories.Repository) *Service {
	return &Service{repo: repo}
}