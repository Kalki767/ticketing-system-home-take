package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ticketing/docs"
)

func SwaggerUI(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", docs.SwaggerUI)
}

func OpenAPISpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml", docs.OpenAPI)
}
