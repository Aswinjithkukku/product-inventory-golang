package handler

import (
	"net/http"
	"strconv"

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

// GetProduct godoc
// @Summary Get a product
// @Description Get product by ID
// @Tags products
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} ent.Product
// @Failure 404 {object} response.ErrorResponse
// @Router /products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	product, err := h.service.GetByID(c.Request.Context(), id)

	if err != nil {
		response.Error(c, http.StatusNotFound, "Product not found", err)
		return
	}
	response.Success(c, http.StatusOK, "Product retrieved successfully", product)
}

// ListProducts godoc
// @Summary List products
// @Description Get list of products with pagination
// @Tags products
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {array} ent.Product
// @Router /products [get]
func (h *ProductHandler) ListProduct(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	offset := (page - 1) * limit

	products, err := h.service.List(c.Request.Context(), offset, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to list products", err)
		return
	}
	response.Success(c, http.StatusOK, "Products retrieved successfully", gin.H{
		"products": products,
		"page":     page,
		"limit":    limit,
	})
}

// UpdateProduct godoc
// @Summary Update a product
// @Description Update product by ID (PATCH - partial update)
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param product body service.UpdateProductInput true "Product data"
// @Success 200 {object} ent.Product
// @Router /products/{id} [patch]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	var input service.UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	product, err := h.service.Update(c.Request.Context(), id, input)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to update product", err)
		return
	}

	response.Success(c, http.StatusOK, "Product updated successfully", product)
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description Soft delete product by ID
// @Tags products
// @Param id path int true "Product ID"
// @Success 204
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid product ID", err)
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to delete product", err)
		return
	}

	response.Success(c, http.StatusNoContent, "Product deleted successfully", nil)
}

// BulkCreateProducts - Advanced endpoint
func (h *ProductHandler) BulkCreateProducts(c *gin.Context) {
	var inputs []service.CreateProductInput
	if err := c.ShouldBindJSON(&inputs); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	products, err := h.service.BulkCreate(c.Request.Context(), inputs)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Bulk create failed", err)
		return
	}

	response.Success(c, http.StatusCreated, "Products created successfully", products)
}
