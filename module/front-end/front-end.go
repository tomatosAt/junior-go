package frontend

import (
	"github.com/gofiber/fiber/v2"
	"github.com/tomatosAt/junior-go/app"
	"github.com/tomatosAt/junior-go/module/front-end/handler"
	"github.com/tomatosAt/junior-go/module/front-end/repositories"
	s "github.com/tomatosAt/junior-go/module/front-end/service"
)

func Create(app *app.Context) error {
	repo, err := repositories.New(app)
	if err != nil {
		return err
	}
	svc := s.New(repo)
	h := handler.NewHandler(svc)
	prefixPath := app.Config.App.PrefixPath + "-fe"
	g := app.Router.Group(prefixPath)
	addRouter(g, h)
	return nil
}

func addRouter(r fiber.Router, h *handler.Handler) {
	v1 := r.Group("/v1")
	v1.Get("", h.CheckHandler)
}
