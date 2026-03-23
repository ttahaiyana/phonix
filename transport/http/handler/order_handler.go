package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/common"
	"github.com/ttahaiyana/phonix/servicies"
	"github.com/ttahaiyana/phonix/transport/dto"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
	"github.com/ttahaiyana/phonix/transport/validation"
)

type OrderHandler struct {
	*BaseHandler
	service *servicies.OrderService
}

func NewOrderHandler(base *BaseHandler) *OrderHandler {
	return &OrderHandler{
		BaseHandler: base,
		service:     servicies.NewOrderService(base.db),
	}

}

// ViewOrder godoc
// @Summary      Get a specific order
// @Description  Returns the details of a specific order for the authenticated user
// @Tags         Orders
// @Produce      json
// @Param        id path int true "Order ID"
// @Success      200 {object} middleware.APIResponse "Order retrieved successfully"
// @Failure      400 {object} middleware.APIResponse "User ID or Order ID invalid"
// @Failure      404 {object} middleware.APIResponse "Order not found"
// @Failure      500 {object} middleware.APIResponse "Database error"
// @Security     ApiKeyAuth
// @Router       /order/{id} [get]
func (h *OrderHandler) ViewOrder(c *gin.Context) {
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

	orderID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	order, err := h.service.GetOrder(userID, *orderID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, order)
}

// MakeOrder godoc
// @Summary      Create a new order
// @Description  Creates a new order for the authenticated user
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Param        order body dto.OrderReq true "Order data"
// @Success      201 {object} middleware.APIResponse "Order created successfully"
// @Failure      400 {object} middleware.APIResponse "User ID invalid or request invalid"
// @Failure      500 {object} middleware.APIResponse "Database error"
// @Security     ApiKeyAuth
// @Router       /order/ [post]
func (h *OrderHandler) MakeOrder(c *gin.Context) {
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

	var orderReq dto.OrderReq
	err := c.BindJSON(&orderReq)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	err = h.validator.Validator.Struct(&orderReq)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		e := validation.MapValidationError(err)
		middleware.RespondWithError(c, http.StatusBadRequest, e)
		return
	}

	order, err := h.service.CreateOrder(userID, &orderReq)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusCreated, order)
}
