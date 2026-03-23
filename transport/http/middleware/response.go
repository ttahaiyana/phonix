package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse represents a unified API response format
// @Description Unified format for all API responses (success or error)
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
	Code    int         `json:"code"`
}

const (
	ResponseKey = "response"
	ErrorKey    = "error"
)

func ResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Written() {
			return
		}

		val, exists := c.Get(ResponseKey)
		if !exists {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Success: false,
				Error:   "no response set",
				Code:    http.StatusInternalServerError,
			})
			return
		}

		response, ok := val.(APIResponse)
		if !ok {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Success: false,
				Error:   "invalid response type",
				Code:    http.StatusInternalServerError,
			})
			return
		}

		c.JSON(response.Code, response)
	}
}

func RespondWithError(c *gin.Context, status int, err interface{}) {
	c.Set(ResponseKey, APIResponse{
		Success: false,
		Error:   err,
		Code:    status,
	})
}

func RespondWithSuccess(c *gin.Context, status int, data interface{}) {
	c.Set(ResponseKey, APIResponse{
		Success: true,
		Data:    data,
		Code:    status,
	})
}
