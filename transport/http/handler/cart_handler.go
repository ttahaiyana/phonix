package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/common"
	"github.com/ttahaiyana/phonix/servicies"
	"github.com/ttahaiyana/phonix/transport/dto"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
)

type CartHandler struct {
	*BaseHandler
	service *servicies.CartService
}

func NewCartHandler(base *BaseHandler) *CartHandler {
	return &CartHandler{
		BaseHandler: base,
		service:     servicies.NewCartService(base.db),
	}
}

// ViewCart godoc
// @Summary      Get all items in the cart
// @Description  Retrieves all items for the authenticated user
// @Tags         Cart
// @Produce      json
// @Success      200 {object} middleware.APIResponse "Cart items retrieved successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid user"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /cart/ [get]
func (h *CartHandler) ViewCart(c *gin.Context) {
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

	items, err := h.service.GetAllFromCart(userID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, items)
}

// AddItem godoc
// @Summary      Add item to cart
// @Description  Adds a product with quantity to the user's cart
// @Tags         Cart
// @Accept       json
// @Produce      json
// @Param        body body dto.OrderItemReq true "Product ID and quantity"
// @Success      202 {object} middleware.APIResponse "Item added to cart successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /cart/ [post]
func (h *CartHandler) AddItem(c *gin.Context) {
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

	var req dto.OrderItemReq
	if err := c.BindJSON(&req); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	item, err := h.service.AddItemToCart(userID, req.ProductID, req.Quantity)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusAccepted, item)
}

// UpdateQuantity godoc
// @Summary      Update quantity of an item
// @Description  Updates the quantity of a specific product in the user's cart
// @Tags         Cart
// @Accept       json
// @Produce      json
// @Param        id path int true "Product ID"
// @Param        body body dto.UpdateQuantityRequest true "New quantity"
// @Success      200 {object} middleware.APIResponse "Quantity updated successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /cart/items/{id} [patch]
func (h *CartHandler) UpdateQuantity(c *gin.Context) {
	productID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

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

	var quantity dto.UpdateQuantityRequest
	if err := c.BindJSON(&quantity); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	item, err := h.service.UpdateItemQuantity(userID, *productID, quantity.Quantity)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, item)
}

// RemoveFromCart godoc
// @Summary      Remove item from cart
// @Description  Deletes a specific product from the user's cart
// @Tags         Cart
// @Produce      json
// @Param        id path int true "Item ID"
// @Success      200 {object} middleware.APIResponse "Item removed successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /cart/items/{id} [delete]
func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	itemID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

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

	if err := h.service.DeleteItemFromCart(userID, *itemID); err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, gin.H{"message": "Item removed successfully"})
}

// ClearCart godoc
// @Summary      Clear all items in the cart
// @Description  Removes all items from the user's cart
// @Tags         Cart
// @Produce      json
// @Success      200 {object} middleware.APIResponse "Cart cleared successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /cart/clear [post]
func (h *CartHandler) ClearCart(c *gin.Context) {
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

	if err := h.service.DeleteAllFromCart(userID); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, gin.H{"message": "Cart cleared successfully"})
}
