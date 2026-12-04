package router

import (
	"github.com/gin-gonic/gin"

	"ticketing/delivery/handler"
	"ticketing/delivery/middleware"
)

type Deps struct {
	Verifier middleware.TokenVerifier
	Auth     *handler.AuthHandler
}

func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	api.GET("/health/", handler.Health)

	authenticated := api.Group("", middleware.Authenticate(d.Verifier))

	api.POST("/auth/register/", d.Auth.Register)
	api.POST("/auth/login/", d.Auth.Login)
	authenticated.GET("/auth/me/", d.Auth.Me)

	return r
}
