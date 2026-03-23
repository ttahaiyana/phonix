package handler

import (
	"log/slog"

	"github.com/ttahaiyana/phonix/config"
	"github.com/ttahaiyana/phonix/db"
	"github.com/ttahaiyana/phonix/logger"
	"github.com/ttahaiyana/phonix/transport/validation"
	"gorm.io/gorm"
)

type BaseHandler struct {
	logger    *slog.Logger
	validator *validation.Validator
	db        *gorm.DB
}

func NewBaseHandler(logger *logger.Logger, db *db.DB, validator *validation.Validator) *BaseHandler {
	return &BaseHandler{
		logger:    logger.Logger,
		validator: validator,
		db:        db.Conn,
	}
}

type HandlerContainer struct {
	CatalogHandler   *CatalogHandler
	CartHandler      *CartHandler
	AdminHandler     *AdminHandler
	OrderHandler     *OrderHandler
	FavoritesHandler *FavoritesHandler
	AuthHandler      *AuthHandler
	ProfileHandler   *ProfileHandler
}

func NewHandlerContainer(logger *logger.Logger, db *db.DB, validator *validation.Validator, config *config.Config) *HandlerContainer {
	base := NewBaseHandler(logger, db, validator)
	return &HandlerContainer{
		CatalogHandler:   NewCatalogHandler(base),
		CartHandler:      NewCartHandler(base),
		AdminHandler:     NewAdminHandler(base),
		OrderHandler:     NewOrderHandler(base),
		FavoritesHandler: NewFavoritesHandler(base),
		AuthHandler:      NewAuthHandler(base, config.Token.Secret),
		ProfileHandler:   NewProfileHandler(base),
	}
}
