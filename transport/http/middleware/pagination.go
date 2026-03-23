package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Limit  int
	Offset int
}

const paginationKey = "pagination"

func PaginationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		limitStr := c.DefaultQuery("limit", "10")
		offsetStr := c.DefaultQuery("offset", "0")

		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 0 {
			limit = 10
		}

		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			offset = 0
		}

		p := Pagination{
			Limit:  limit,
			Offset: offset,
		}

		c.Set(paginationKey, p)

		c.Next()
	}
}

func GetPagination(c *gin.Context) Pagination {
	if p, ok := c.Get(paginationKey); ok {
		return p.(Pagination)
	}
	return Pagination{Limit: 10, Offset: 0}
}
