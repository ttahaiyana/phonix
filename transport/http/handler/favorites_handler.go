package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/common"
	"github.com/ttahaiyana/phonix/servicies"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
)

type FavoritesHandler struct {
	*BaseHandler
	service *servicies.FavoritesService
}

func NewFavoritesHandler(base *BaseHandler) *FavoritesHandler {
	return &FavoritesHandler{
		BaseHandler: base,
		service:     servicies.NewFavoritesService(base.db),
	}
}

// ViewFavorites godoc
// @Summary      Get user's favorite products
// @Description  Returns all favorite products for the authenticated user
// @Tags         Favorites
// @Produce      json
// @Success      200 {object} middleware.APIResponse "Favorites retrieved successfully"
// @Failure      400 {object} middleware.APIResponse "User ID not found or invalid"
// @Failure      500 {object} middleware.APIResponse "Database error"
// @Security     ApiKeyAuth
// @Router       /favorites/ [get]
func (h *FavoritesHandler) ViewFavorites(c *gin.Context) {
	id, ok := c.Get("userID")
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UnreachableUser)
		return
	}

	userIDfl, ok := id.(float64)
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	userID := uint(userIDfl)

	items, err := h.service.GetAllFromFavorites(userID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, items)
}

// RemoveFavorite godoc
// @Summary      Remove product from favorites
// @Description  Removes a product from the authenticated user's favorites list
// @Tags         Favorites
// @Produce      json
// @Param        id path int true "Product ID"
// @Success      200 {object} middleware.APIResponse "Item removed successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      404 {object} middleware.APIResponse "Item not found"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /catalog/{id}/favorite [delete]
func (h *FavoritesHandler) RemoveFavorite(c *gin.Context) {
	id, ok := c.Get("userID")
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UnreachableUser)
		return
	}

	userIDfl, ok := id.(float64)
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	userID := uint(userIDfl)

	itemID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	err = h.service.RemoveItemFromFavorites(userID, *itemID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, nil)
}

// AddFavorite godoc
// @Summary      Add product to favorites
// @Description  Adds a product to the authenticated user's favorites list
// @Tags         Favorites
// @Accept       json
// @Produce      json
// @Param        id path int true "Product ID"
// @Success      200 {object} middleware.APIResponse "Item added successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /catalog/{id}/favorite [post]
func (h *FavoritesHandler) AddFavorite(c *gin.Context) {
	id, ok := c.Get("userID")
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UnreachableUser)
		return
	}

	userIDfl, ok := id.(float64)
	if !ok {
		middleware.RespondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	userID := uint(userIDfl)

	itemID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	item, err := h.service.AddItemToFavorites(userID, *itemID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, item)
}
