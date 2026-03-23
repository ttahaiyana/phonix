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

type AdminHandler struct {
	*BaseHandler
	service *servicies.AdminService
}

func NewAdminHandler(base *BaseHandler) *AdminHandler {
	return &AdminHandler{
		BaseHandler: base,
		service:     servicies.NewAdminService(base.db),
	}
}

// AddProduct godoc
// @Summary      Add a new product
// @Description  Adds a new product to the catalog
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Param        product  body  dto.Product  true  "Product data"
// @Success      201 {object} middleware.APIResponse "Product created successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /admin/products [post]
func (h *AdminHandler) AddProduct(c *gin.Context) {
	var product dto.Product

	if err := c.BindJSON(&product); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	if err := h.validator.Validator.Struct(&product); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, validation.MapValidationError(err))
		return
	}

	newProduct, err := h.service.AddProduct(&product)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusCreated, newProduct)
}

// DeleteProduct godoc
// @Summary      Delete a product
// @Description  Deletes product from catalog by ID
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Param        id  path  int  true  "Product ID"
// @Success      200 {object} middleware.APIResponse "Product deleted successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid ID"
// @Failure      404 {object} middleware.APIResponse "Product not found"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /admin/products/{id} [delete]
func (h *AdminHandler) DeleteProduct(c *gin.Context) {
	id, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	if err := h.service.DeleteProduct(*id); err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

// EditProduct godoc
// @Summary      Update a product
// @Description  Updates product fields by ID
// @Tags         Admin
// @Accept       json
// @Produce      json
// @Param        id       path  int                  true  "Product ID"
// @Param        product  body  dto.UpdateProduct   true  "Fields to update"
// @Success      200 {object} middleware.APIResponse "Product updated successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      404 {object} middleware.APIResponse "Product not found"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Security     ApiKeyAuth
// @Router       /admin/products/{id} [patch]
func (h *AdminHandler) EditProduct(c *gin.Context) {
	productID, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	var fieldsToUpdate dto.UpdateProduct
	if err := c.BindJSON(&fieldsToUpdate); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	if err := h.validator.Validator.Struct(&fieldsToUpdate); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, validation.MapValidationError(err))
		return
	}

	updates := dto.MapUpdateProduct(&fieldsToUpdate)

	product, err := h.service.UpdateProduct(*productID, updates)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, product)
}
