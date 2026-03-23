package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/servicies"
	"github.com/ttahaiyana/phonix/transport/dto"
	"github.com/ttahaiyana/phonix/transport/http/middleware"
	"github.com/ttahaiyana/phonix/transport/validation"
)

type AuthHandler struct {
	*BaseHandler
	service *servicies.AuthService
}

func NewAuthHandler(base *BaseHandler, token string) *AuthHandler {
	return &AuthHandler{
		BaseHandler: base,
		service:     servicies.NewAuthService(base.db, token),
	}
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account with email and password
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "User registration data"
// @Success      200 {object} middleware.APIResponse "User registered successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.BindJSON(&req); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	if err := h.validator.Validator.Struct(&req); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, validation.MapValidationError(err))
		return
	}

	resp, err := h.service.Register(&req)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, resp)
}

// Login godoc
// @Summary      User login
// @Description  Logs in user and returns access and refresh tokens
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "User login data"
// @Success      200 {object} middleware.APIResponse "User logged in successfully"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Failure      401 {object} middleware.APIResponse "Unauthorized"
// @Failure      500 {object} middleware.APIResponse "Server error"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.BindJSON(&req); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, apperrors.InvalidJSONRequestErr)
		return
	}

	if err := h.validator.Validator.Struct(&req); err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusBadRequest, validation.MapValidationError(err))
		return
	}

	resp, err := h.service.Login(&req)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		status, e := apperrors.DefineError(err)
		middleware.RespondWithError(c, status, e)
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, resp)
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Refreshes the user's access token using a valid refresh token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer {refresh_token}"
// @Success      200 {object} middleware.APIResponse "Token refreshed successfully"
// @Failure      401 {object} middleware.APIResponse "Unauthorized"
// @Failure      400 {object} middleware.APIResponse "Invalid request"
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		middleware.RespondWithError(c, http.StatusUnauthorized, "authorization header missing")
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		middleware.RespondWithError(c, http.StatusUnauthorized, "invalid Authorization header format")
		return
	}

	token := parts[1]

	resp, err := h.service.RefreshTokens(token)
	if err != nil {
		c.Set(middleware.ErrorKey, err)
		middleware.RespondWithError(c, http.StatusUnauthorized, "token is invalid")
		return
	}

	middleware.RespondWithSuccess(c, http.StatusOK, resp)
}
