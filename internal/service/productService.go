package service

import (
	"context"

	"github.com/aswinjithkukku/product-inventory-api/ent"
	"github.com/aswinjithkukku/product-inventory-api/ent/product"
)

type ProductService struct {
	client *ent.Client
}

func NewProductService(client *ent.Client) *ProductService {
	return &ProductService{
		client: client,
	}
}

// Create Product.
type CreateProductInput struct {
	Name        string
	Description string
	Price       float64
	Stock       int
	SKU         string
}

func (s *ProductService) Create(ctx context.Context, input CreateProductInput) (*ent.Product, error) {
	return s.client.Product.Create().
		SetName(input.Name).
		SetDescription(input.Description).
		SetPrice(input.Price).
		SetStock(input.Stock).
		SetSku(input.SKU).
		Save(ctx)
}

// Get single product - By ID.
func (s *ProductService) GetByID(ctx context.Context, id int) (*ent.Product, error) {
	return s.client.Product.Query().
		Where(product.ID(id)).
		Only(ctx)
}

// Get List of product - Paginated.
func (s *ProductService) List(ctx context.Context, offset, limit int) ([]*ent.Product, error) {
	return s.client.Product.Query().
		Where(product.IsActive(true)).
		Offset(offset).
		Limit(limit).
		Order(ent.Desc(product.FieldCreatedAt)).
		All(ctx)
}
