package http

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(h *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	v1 := r.Group("/api/v1")
	{
		products := v1.Group("/products")
		products.POST("", h.CreateProduct)
		products.GET("", h.GetProductList)
		products.DELETE("/:id", h.DeleteProduct)
	}

	return r
}
