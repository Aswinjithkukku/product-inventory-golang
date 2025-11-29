package handler

import (
	"net/http"
	"strconv"

	"github.com/aswinjithkukku/product-inventory-api/internal/service"
	"github.com/aswinjithkukku/product-inventory-api/package/response"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	service *service.OrderService
}

func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

// CreateOrder godoc
// @Summary Create a new order
// @Description Create order with multiple items (uses transaction)
// @Tags orders
// @Accept json
// @Produce json
// @Param order body service.CreateOrderInput true "Order data"
// @Success 201 {object} ent.Order
// @Failure 400 {object} response.ErrorResponse
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var input service.CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	order, err := h.service.CreateOrder(c.Request.Context(), input)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create order", err)
		return
	}

	response.Success(c, http.StatusCreated, "Order created successfully", order)
}

// GetOrder godoc
// @Summary Get order by ID
// @Description Get order details with items and products
// @Tags orders
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} ent.Order
// @Failure 404 {object} response.ErrorResponse
// @Router /orders/{id} [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	order, err := h.service.GetOrderWithItems(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Order not found", err)
		return
	}

	response.Success(c, http.StatusOK, "Order retrieved successfully", order)
}

// ListOrders godoc
// @Summary List orders
// @Description Get list of orders with pagination
// @Tags orders
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {array} ent.Order
// @Router /orders [get]
func (h *OrderHandler) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	offset := (page - 1) * limit

	orders, err := h.service.List(c.Request.Context(), offset, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve orders", err)
		return
	}

	response.Success(c, http.StatusOK, "Orders retrieved successfully", gin.H{
		"orders": orders,
		"page":   page,
		"limit":  limit,
	})
}

// UpdateOrderStatus godoc
// @Summary Update order status
// @Description Update the status of an order
// @Tags orders
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Param status body service.UpdateOrderStatusInput true "Status update"
// @Success 200 {object} ent.Order
// @Router /orders/{id}/status [patch]
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	var input service.UpdateOrderStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	order, err := h.service.UpdateStatus(c.Request.Context(), id, input.Status)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to update order status", err)
		return
	}

	response.Success(c, http.StatusOK, "Order status updated successfully", order)
}

// CancelOrder godoc
// @Summary Cancel an order
// @Description Cancel order and restore stock
// @Tags orders
// @Param id path int true "Order ID"
// @Success 200 {object} response.SuccessResponse
// @Router /orders/{id}/cancel [post]
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	if err := h.service.CancelOrder(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to cancel order", err)
		return
	}

	response.Success(c, http.StatusOK, "Order cancelled successfully", nil)
}

// ProcessOrder godoc
// @Summary Process an order asynchronously
// @Description Start async order processing
// @Tags orders
// @Param id path int true "Order ID"
// @Success 202 {object} response.SuccessResponse
// @Router /orders/{id}/process [post]
func (h *OrderHandler) ProcessOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	// Start async processing
	errChan := h.service.ProcessOrderAsync(c.Request.Context(), id)

	// Return immediately
	response.Success(c, http.StatusAccepted, "Order processing started", gin.H{
		"order_id": id,
		"status":   "processing",
	})

	// Handle result in background
	go func() {
		if err := <-errChan; err != nil {
			// Log error (in production, you'd want proper error handling)
			println("Order processing error:", err.Error())
		}
	}()
}
