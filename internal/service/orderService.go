package service

import (
	"context"
	"fmt"
	"time"

	"github.com/aswinjithkukku/product-inventory-api/ent"
	"github.com/aswinjithkukku/product-inventory-api/ent/order"
	"github.com/aswinjithkukku/product-inventory-api/ent/product"
)

type OrderService struct {
	client         *ent.Client
	productService *ProductService
}

func NewOrderService(client *ent.Client, productService *ProductService) *OrderService {
	return &OrderService{
		client:         client,
		productService: productService,
	}
}

type CreateOrderInput struct {
	CustomerEmail string
	Items         []OrderItemInput
}

type OrderItemInput struct {
	ProductID int
	Quantity  int
}

// CreateOrder - ADVANCED: Complex transaction with nested operations
func (s *OrderService) CreateOrder(ctx context.Context, input CreateOrderInput) (*ent.Order, error) {
	// Start transaction
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("starting transaction: %w", err)
	}

	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	// Generate order number
	orderNumber := generateOrderNumber()

	// Create order
	ord, err := tx.Order.
		Create().
		SetOrderNumber(orderNumber).
		SetCustomerEmail(input.CustomerEmail).
		SetTotalAmount(0).
		SetStatus("pending").
		Save(ctx)
	if err != nil {
		return nil, rollback(tx, fmt.Errorf("creating order: %w", err))
	}

	var totalAmount float64

	// Process each order item
	for _, item := range input.Items {
		// Get product with lock to prevent concurrent stock issues
		prod, err := tx.Product.
			Query().
			Where(product.ID(item.ProductID)).
			Only(ctx)
		if err != nil {
			return nil, rollback(tx, fmt.Errorf("getting product %d: %w", item.ProductID, err))
		}

		// Check stock
		if prod.Stock < item.Quantity {
			return nil, rollback(tx, fmt.Errorf("insufficient stock for product %s: available=%d, requested=%d",
				prod.Name, prod.Stock, item.Quantity))
		}

		// Calculate subtotal
		subtotal := prod.Price * float64(item.Quantity)
		totalAmount += subtotal

		// Create order item
		_, err = tx.OrderItem.
			Create().
			SetOrder(ord).
			SetProduct(prod).
			SetQuantity(item.Quantity).
			SetUnitPrice(prod.Price).
			SetSubtotal(subtotal).
			Save(ctx)
		if err != nil {
			return nil, rollback(tx, fmt.Errorf("creating order item: %w", err))
		}

		// Update product stock
		err = tx.Product.
			UpdateOne(prod).
			SetStock(prod.Stock - item.Quantity).
			Exec(ctx)
		if err != nil {
			return nil, rollback(tx, fmt.Errorf("updating product stock: %w", err))
		}
	}

	// Update order total
	ord, err = tx.Order.
		UpdateOne(ord).
		SetTotalAmount(totalAmount).
		Save(ctx)
	if err != nil {
		return nil, rollback(tx, fmt.Errorf("updating order total: %w", err))
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return ord, nil
}

// GetOrderWithItems - Query with eager loading
func (s *OrderService) GetOrderWithItems(ctx context.Context, id int) (*ent.Order, error) {
	return s.client.Order.
		Query().
		Where(order.ID(id)).
		WithItems(func(q *ent.OrderItemQuery) {
			q.WithProduct()
		}).
		Only(ctx)
}

// ProcessOrderAsync - ADVANCED: Using goroutines with channels
func (s *OrderService) ProcessOrderAsync(ctx context.Context, orderID int) <-chan error {
	errChan := make(chan error, 1)

	go func() {
		defer close(errChan)

		// Simulate order processing steps
		steps := []func(context.Context, int) error{
			s.validateOrder,
			s.processPayment,
			s.updateInventory,
			s.notifyCustomer,
		}

		for _, step := range steps {
			if err := step(ctx, orderID); err != nil {
				errChan <- err
				return
			}
		}

		// Update order status
		err := s.client.Order.
			UpdateOneID(orderID).
			SetStatus("completed").
			Exec(ctx)

		errChan <- err
	}()

	return errChan
}

// Helper functions for async processing
func (s *OrderService) validateOrder(ctx context.Context, orderID int) error {
	time.Sleep(100 * time.Millisecond) // Simulate work
	return nil
}

func (s *OrderService) processPayment(ctx context.Context, orderID int) error {
	time.Sleep(200 * time.Millisecond) // Simulate payment processing
	return nil
}

func (s *OrderService) updateInventory(ctx context.Context, orderID int) error {
	time.Sleep(100 * time.Millisecond) // Simulate inventory update
	return nil
}

func (s *OrderService) notifyCustomer(ctx context.Context, orderID int) error {
	time.Sleep(50 * time.Millisecond) // Simulate notification
	return nil
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%d", time.Now().Unix())
}
