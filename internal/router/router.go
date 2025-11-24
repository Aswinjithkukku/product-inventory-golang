package router

import (
	"github.com/aswinjithkukku/product-inventory-api/internal/handler"
	"github.com/aswinjithkukku/product-inventory-api/internal/handler/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Router struct {
	engine         *gin.Engine
	productHandler *handler.ProductHandler
	logger         *zap.Logger
}

func NewRouter(productHandler *handler.ProductHandler, logger *zap.Logger) *Router {
	return &Router{
		engine:         gin.Default(),
		productHandler: productHandler,
		logger:         logger,
	}
}

func (r *Router) Setup() *gin.Engine {
	r.engine.Use(middleware.Logger(r.logger))
	r.engine.Use(middleware.ErrorHandler())

	r.engine.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	v1 := r.engine.Group("/api/v1")
	{
		products := v1.Group("/products")
		{
			products.POST("", r.productHandler.CreateProduct)
			// products.GET("", r.productHandler.ListProducts)
			// products.GET("/:id", r.productHandler.GetProduct)
		}
	}

	return r.engine
}
