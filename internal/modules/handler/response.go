package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Response(c *gin.Context, data gin.H) {
	ResponseWithStatus(c, http.StatusOK, data)
}

func ResponseWithStatus(c *gin.Context, status int, data gin.H) {
	c.JSON(status, gin.H{
		"data": data,
	})
}
