package handler

import "github.com/gin-gonic/gin"

func Healthz() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, gin.H{
			"data": "healthz",
		})

	}
}
