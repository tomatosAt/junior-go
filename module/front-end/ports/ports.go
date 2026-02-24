package ports

import (
	"github.com/sirupsen/logrus"
	"github.com/tomatosAt/junior-go/config"
)

type Repository interface {
	AppCfg() *config.Config
	Module() string
	Log() *logrus.Entry
	DB() *config.Client
}

type Service interface {
	
}
