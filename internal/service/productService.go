package service

import (
	"context"
	"fmt"
	"sync"
	"time"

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

type UpdateProductInput struct {
	Name        *string
	Description *string
	Price       *float64
	Stock       *int
}

// Update Product.
func (s *ProductService) Update(ctx context.Context, id int, input UpdateProductInput) (*ent.Product, error) {
	updateQuery := s.client.Product.UpdateOneID(id)

	if input.Name != nil {
		updateQuery.SetName(*input.Name)
	}
	if input.Description != nil {
		updateQuery.SetDescription(*input.Description)
	}
	if input.Price != nil {
		updateQuery.SetPrice(*input.Price)
	}
	if input.Stock != nil {
		updateQuery.SetStock(*input.Stock)
	}

	return updateQuery.Save(ctx)
}

// Delete Product - Soft delete
func (s *ProductService) Delete(ctx context.Context, id int) error {
	return s.client.Product.
		UpdateOneID(id).
		SetIsActive(false).
		Exec(ctx)
}

// BulkCreate Product.
func (s *ProductService) BulkCreate(ctx context.Context, inputs []CreateProductInput) ([]*ent.Product, error) {
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		products []*ent.Product
		errors   []error
	)

	// Use a semaphore to limit concurrent goroutines
	semaphore := make(chan struct{}, 5)

	for _, input := range inputs {
		wg.Add(1)
		semaphore <- struct{}{} // Acquire

		go func(inp CreateProductInput) {
			defer wg.Done()
			defer func() { <-semaphore }() // Release

			opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			prod, err := s.Create(opCtx, inp)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errors = append(errors, err)
			} else {
				products = append(products, prod)
			}
		}(input)
	}

	wg.Wait()

	if len(errors) > 0 {
		return products, fmt.Errorf("bulk create completed with %d errors", len(errors))
	}

	return products, nil
}

// UpdateStock Product.
func (s *ProductService) UpdateStock(ctx context.Context, productID int, quantity int) error {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}

	// Defer rollback in case of panic or error
	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	prod, err := tx.Product.
		Query().
		Where(product.ID(productID)).
		Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("querying product: %w", err))
	}

	newStock := prod.Stock + quantity
	if newStock < 0 {
		return rollback(tx, fmt.Errorf("insufficient stock: current=%d, requested=%d", prod.Stock, -quantity))
	}

	err = tx.Product.
		UpdateOne(prod).
		SetStock(newStock).
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("updating stock: %w", err))
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// Function for rollback
func rollback(tx *ent.Tx, err error) error {
	if rerr := tx.Rollback(); rerr != nil {
		err = fmt.Errorf("%w: rolling back transaction: %v", err, rerr)
	}
	return err
}
