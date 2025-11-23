package handler

import "github.com/aswinjithkukku/product-inventory-api/internal/service"

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}
