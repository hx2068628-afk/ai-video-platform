package router

import (
	"ai-video-platform/handler"

	"github.com/gin-gonic/gin"
)

func Router() {
	r := gin.Default()
	t := r.Group("/test")
	t.GET("/health", handler.Healthz())
	r.Run()
}
