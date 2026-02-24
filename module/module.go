package module

import (
	"github.com/tomatosAt/junior-go/app"
	frontend "github.com/tomatosAt/junior-go/module/front-end"
)

func Create(a *app.App) error {
	l := a.NewLogger().WithField("module", "global")
	if err := frontend.Create(a.Context); err != nil {
		l.Errorln("[x] Create FrontEndAPI module error -:", err)
		return err
	}
	return nil
}
