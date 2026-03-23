// @title Phonix API
// @version 1.0
// @description API для магазина Phonix
// @host localhost:8080
// @BasePath /phonix/v1
// @schemes http
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"log"

	"github.com/ttahaiyana/phonix/app"
	"github.com/ttahaiyana/phonix/config"
	_ "github.com/ttahaiyana/phonix/docs"
)

func main() {
	conf := config.GetConfig()
	if conf == nil {
		log.Fatal("config is nil")
	}

	app, err := app.New(conf)
	if err != nil {
		log.Fatalf("failed to set app err: %v", err)
	}

	if err := app.Start(); err != nil {
		log.Fatalf("failed to start app execution err: %v", err)
	}
}
