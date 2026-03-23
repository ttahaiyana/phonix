package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/ttahaiyana/phonix/config"
	"github.com/ttahaiyana/phonix/db"
	"github.com/ttahaiyana/phonix/logger"
	"github.com/ttahaiyana/phonix/server"
	"github.com/ttahaiyana/phonix/transport/http/handler"
	"github.com/ttahaiyana/phonix/transport/http/routes"
	"github.com/ttahaiyana/phonix/transport/validation"
)

type App struct {
	config    *config.Config
	logger    *logger.Logger
	db        *db.DB
	server    *server.Server
	validator *validation.Validator
}

func New(config *config.Config) (*App, error) {
	logger, err := logger.NewLogger(config)
	if err != nil {
		return nil, err
	}

	database, err := db.NewDB(config)
	if err != nil {
		return nil, err
	}

	app := App{
		config:    config,
		logger:    logger,
		db:        database,
		server:    server.NewServer(config.Server.Port),
		validator: validation.NewValidator(),
	}

	err = db.RunMigrations(database.Conn)
	if err != nil {
		return nil, err
	}

	handlers := handler.NewHandlerContainer(app.logger, app.db, app.validator, app.config)
	routes.Register(app.server.Router, handlers, app.logger, config)

	return &app, nil
}

func (a *App) Start() error {
	go func() {
		if err := a.server.Server.ListenAndServe(); err != nil {
			log.Fatalf("failed to listen and serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, shutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdown()

	err := a.server.Server.Shutdown(ctx)

	return err
}
