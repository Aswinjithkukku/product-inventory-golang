package handler

import (
	"net/http"

	"github.com/aswinjithkukku/product-inventory-api/internal/service"
	"github.com/aswinjithkukku/product-inventory-api/package/response"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// CreateProduct godoc
// @Summary Create a product
// @Description Create a new product
// @Tags products
// @Accept json
// @Produce json
// @Param product body service.CreateProductInput true "Product data"
// @Success 201 {object} ent.Product
// @Failure 400 {object} response.ErrorResponse
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var input service.CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	product, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create product", err)
		return
	}
	response.Success(c, http.StatusCreated, "Product Created Successfully.", product)

}
