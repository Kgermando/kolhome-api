package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const pageMax = 10_000

// Page lit ?page= (1 par défaut).
func Page(c *gin.Context) (int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	return page, err == nil && page >= 1 && page <= pageMax
}
