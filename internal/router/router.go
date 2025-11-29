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
	orderHandler   *handler.OrderHandler
	logger         *zap.Logger
}

func NewRouter(productHandler *handler.ProductHandler, orderHandler *handler.OrderHandler, logger *zap.Logger) *Router {
	return &Router{
		engine:         gin.Default(),
		productHandler: productHandler,
		orderHandler:   orderHandler,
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
			products.GET("", r.productHandler.ListProduct)
			products.GET("/:id", r.productHandler.GetProduct)
			products.PATCH("/:id", r.productHandler.UpdateProduct)
			products.PUT("/:id", r.productHandler.UpdateProduct)
			products.DELETE("/:id", r.productHandler.DeleteProduct)
			products.POST("/bulk", r.productHandler.BulkCreateProducts)
		}

		// Order routes
		orders := v1.Group("/orders")
		{
			orders.POST("", r.orderHandler.CreateOrder)
			orders.GET("", r.orderHandler.ListOrders)
			orders.GET("/:id", r.orderHandler.GetOrder)
			orders.PATCH("/:id/status", r.orderHandler.UpdateOrderStatus)
			orders.POST("/:id/cancel", r.orderHandler.CancelOrder)
			orders.POST("/:id/process", r.orderHandler.ProcessOrder)
		}
	}

	return r.engine
}
