package service

import (
	"github.com/aswinjithkukku/product-inventory-api/ent"
)

type ProductService struct {
	client *ent.Client
}

func NewProductService(client *ent.Client) *ProductService {
	return &ProductService{
		client: client,
	}
}

// Create.
// func (s *ProductService) create(ctx context.Context, input CreateProductInput){}
