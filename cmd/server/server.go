package main

import (
	"log"
	"os"

	"github.com/tomatosAt/junior-go/app"
	"github.com/tomatosAt/junior-go/config"
	"github.com/tomatosAt/junior-go/module"
)

func startServer() {
	cfg := config.LoadConfig("config.yml")
	a := app.New(cfg)
	// router
	if err := module.Create(a); err != nil {
		log.Println("[x] Start create module failed -:", err)
		os.Exit(1)
	}

	if err := a.Router.Listen(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
