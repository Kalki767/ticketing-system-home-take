package router

import (
	"github.com/gin-gonic/gin"

	"ticketing/delivery/handler"
)

func New() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	api.GET("/health", handler.Health)

	return r
}
