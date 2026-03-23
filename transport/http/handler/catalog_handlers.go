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

type CatalogHandler struct {
	*BaseHandler
	service *servicies.CatalogService
}

func NewCatalogHandler(base *BaseHandler) *CatalogHandler {
	return &CatalogHandler{
		BaseHandler: base,
		service:     servicies.NewCatalogService(base.db),
	}
}

// ListProducts godoc
// @Summary      List products
// @Description  Returns a paginated list of products, optionally filtered
// @Tags         Catalog
// @Accept       json
// @Produce      json
// @Param        limit query int false "Number of products per page"
// @Param        offset query int false "Offset for pagination"
// @Param        name query string false "Filter by product name"
// @Param        category query string false "Filter by category"
// @Success      200 {object} middleware.APIResponse "Products retrieved successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Router       /catalog/ [get]
func (h *CatalogHandler) ListProducts(c *gin.Context) {
	pagination := middleware.GetPagination(c)

	var filter dto.ProductFilter
	if err := c.BindQuery(&filter); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	if err := h.validator.Validator.Struct(&filter); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, validation.MapValidationError(err))
		return
	}

	filter.Limit = pagination.Limit
	filter.Offset = pagination.Offset

	products, err := h.service.GetAllProducts(&filter)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusInternalServerError, apperrors.DatabaseErr)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, products)
}

// ViewProduct godoc
// @Summary      Get product by ID
// @Description  Retrieves a single product by its ID
// @Tags         Catalog
// @Produce      json
// @Param        id path int true "Product ID"
// @Success      200 {object} middleware.APIResponse "Product retrieved successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid ID"
// @Failure      404 {object} middleware.APIResponse "Product not found"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Router       /catalog/{id} [get]
func (h *CatalogHandler) ViewProduct(c *gin.Context) {
	id, err := common.ParseToUint(c.Param("id"))
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.UncastedToUintErr)
		return
	}

	product, err := h.service.GetProduct(*id)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, product)
}

// SearchByName godoc
// @Summary      Search products by name
// @Description  Returns products matching the search query
// @Tags         Catalog
// @Produce      json
// @Param        search query string true "Search term"
// @Success      200 {object} middleware.APIResponse "Products retrieved successfully"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Router       /catalog/search [get]
func (h *CatalogHandler) SearchByName(c *gin.Context) {
	search := c.Query("search")

	products, err := h.service.SearchProductByName(search)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, products)
}
