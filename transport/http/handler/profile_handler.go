package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/servicies"
	"github.com/ttahaiyana/phonix/transport/dto"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
	"github.com/ttahaiyana/phonix/transport/validation"
)

type ProfileHandler struct {
	*BaseHandler
	service *servicies.ProfileService
}

func NewProfileHandler(base *BaseHandler) *ProfileHandler {
	return &ProfileHandler{
		BaseHandler: base,
		service:     servicies.NewProfileService(base.db),
	}
}

const (
	firstname = "firstname"
	lastname  = "lastname"
	email     = "email"
	phone     = "phone"
)

// ViewProfile godoc
// @Summary      Get current user profile
// @Description  Returns profile information of the authenticated user
// @Tags         Profile
// @Produce      json
// @Success      200 {object} middleware.APIResponse
// @Failure      400 {object} middleware.APIResponse
// @Failure      404 {object} middleware.APIResponse
// @Failure      500 {object} middleware.APIResponse
// @Security     ApiKeyAuth
// @Router       /profile/ [get]
func (h *ProfileHandler) ViewProfile(c *gin.Context) {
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

	profile, err := h.service.GetProfile(userID)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, profile)
}

// EditProfile godoc
// @Summary      Update current user profile
// @Description  Updates profile fields (firstname, lastname, email, phone) of the authenticated user
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        profile body dto.Profile true "Profile fields to update"
// @Success      200 {object} middleware.APIResponse
// @Failure      400 {object} middleware.APIResponse
// @Failure      500 {object} middleware.APIResponse
// @Security     ApiKeyAuth
// @Router       /profile/ [patch]
func (h *ProfileHandler) EditProfile(c *gin.Context) {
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

	var fieldsToUpdate dto.Profile

	err := c.BindJSON(&fieldsToUpdate)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	err = h.validator.Validator.Struct(&fieldsToUpdate)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		e := validation.MapValidationError(err)
		middleware.RespondWithError(c, http.StatusBadRequest, e)
		return
	}

	updates := make(map[string]any)

	if fieldsToUpdate.Firstname != nil {
		updates[firstname] = fieldsToUpdate.Firstname
	}
	if fieldsToUpdate.Lastname != nil {
		updates[lastname] = fieldsToUpdate.Lastname
	}
	if fieldsToUpdate.Email != nil {
		updates[email] = fieldsToUpdate.Email
	}
	if fieldsToUpdate.Phone != nil {
		updates[phone] = fieldsToUpdate.Phone
	}

	profile, err := h.service.UpdateProfile(userID, updates)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, profile)
}
