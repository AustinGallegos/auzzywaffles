package routes

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPageSize = 10
	maxPageSize     = 50
)

type paginationParams struct {
	limit  int32
	offset int32
}

func parsePagination(c *gin.Context) (paginationParams, bool) {
	limit := int32(defaultPageSize)
	if limitStr := c.Query("limit"); limitStr != "" {
		value, err := strconv.Atoi(limitStr)
		if err != nil || value <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return paginationParams{}, false
		}
		if value > maxPageSize {
			value = maxPageSize
		}
		limit = int32(value)
	}

	page := int32(0)
	if pageStr := c.Query("page"); pageStr != "" {
		value, err := strconv.Atoi(pageStr)
		if err != nil || value < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return paginationParams{}, false
		}
		page = int32(value)
	}

	offset64 := int64(page) * int64(limit)
	if offset64 > math.MaxInt32 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
		return paginationParams{}, false
	}

	return paginationParams{limit: limit, offset: int32(offset64)}, true
}
