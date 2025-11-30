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

// Input structs
type CreateOrderInput struct {
	CustomerEmail string           `json:"customer_email" binding:"required,email"`
	Items         []OrderItemInput `json:"items" binding:"required,min=1"`
}

type OrderItemInput struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
	Quantity  int `json:"quantity" binding:"required,gt=0"`
}

type UpdateOrderStatusInput struct {
	Status string `json:"status" binding:"required,oneof=pending processing completed cancelled"`
}

// CreateOrder - Complex transaction with stock management
func (s *OrderService) CreateOrder(ctx context.Context, input CreateOrderInput) (*ent.Order, error) {
	// Start transaction
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("starting transaction: %w", err)
	}

	// Defer rollback in case of panic or error
	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	// Generate unique order number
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
			ForUpdate().
			Only(ctx)
		if err != nil {
			return nil, rollback(tx, fmt.Errorf("getting product %d: %w", item.ProductID, err))
		}

		// Check if product is active
		if !prod.IsActive {
			return nil, rollback(tx, fmt.Errorf("product %s is not active", prod.Name))
		}

		// Check stock availability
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

// GetByID - Get order by ID
func (s *OrderService) GetByID(ctx context.Context, id int) (*ent.Order, error) {
	return s.client.Order.
		Query().
		Where(order.ID(id)).
		Only(ctx)
}

// GetOrderWithItems - Get order with all items and product details
func (s *OrderService) GetOrderWithItems(ctx context.Context, id int) (*ent.Order, error) {
	return s.client.Order.
		Query().
		Where(order.ID(id)).
		WithItems(func(q *ent.OrderItemQuery) {
			q.WithProduct()
		}).
		Only(ctx)
}

// List - Get all orders with pagination
func (s *OrderService) List(ctx context.Context, offset, limit int) ([]*ent.Order, error) {
	return s.client.Order.
		Query().
		Offset(offset).
		Limit(limit).
		Order(ent.Desc(order.FieldCreatedAt)).
		All(ctx)
}

// UpdateStatus - Update order status
func (s *OrderService) UpdateStatus(ctx context.Context, id int, status string) (*ent.Order, error) {
	return s.client.Order.
		UpdateOneID(id).
		SetStatus(order.Status(status)).
		Save(ctx)
}

// CancelOrder - Cancel order and restore stock
func (s *OrderService) CancelOrder(ctx context.Context, id int) error {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}

	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	// Get order with items
	ord, err := tx.Order.
		Query().
		Where(order.ID(id)).
		WithItems(func(q *ent.OrderItemQuery) {
			q.WithProduct()
		}).
		Only(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("getting order: %w", err))
	}

	// Check if order can be cancelled
	if ord.Status == "completed" || ord.Status == "cancelled" {
		return rollback(tx, fmt.Errorf("cannot cancel order with status: %s", ord.Status))
	}

	// Restore stock for each item
	for _, item := range ord.Edges.Items {
		prod := item.Edges.Product
		err := tx.Product.
			UpdateOne(prod).
			SetStock(prod.Stock + item.Quantity).
			Exec(ctx)
		if err != nil {
			return rollback(tx, fmt.Errorf("restoring stock for product %d: %w", prod.ID, err))
		}
	}

	// Update order status to cancelled
	err = tx.Order.
		UpdateOne(ord).
		SetStatus(order.Status("cancelled")).
		Exec(ctx)
	if err != nil {
		return rollback(tx, fmt.Errorf("updating order status: %w", err))
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// ProcessOrderAsync - ADVANCED: Async order processing with goroutines
func (s *OrderService) ProcessOrderAsync(ctx context.Context, orderID int) <-chan error {
	errChan := make(chan error, 1)

	go func() {
		defer close(errChan)

		// Simulate order processing steps
		steps := []struct {
			name string
			fn   func(context.Context, int) error
		}{
			{"validate", s.validateOrder},
			{"process_payment", s.processPayment},
			{"notify_customer", s.notifyCustomer},
		}

		for _, step := range steps {
			if err := step.fn(ctx, orderID); err != nil {
				errChan <- fmt.Errorf("%s failed: %w", step.name, err)
				return
			}
		}

		// Update order status to processing
		err := s.client.Order.
			UpdateOneID(orderID).
			SetStatus("processing").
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

func (s *OrderService) notifyCustomer(ctx context.Context, orderID int) error {
	time.Sleep(50 * time.Millisecond) // Simulate notification
	return nil
}

// Helper function to generate order number
func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%d", time.Now().Unix())
}

// Helper function for rollback (reused from product_service)
// func rollback(tx *ent.Tx, err error) error {
//     if rerr := tx.Rollback(); rerr != nil {
//         err = fmt.Errorf("%w: rolling back transaction: %v", err, rerr)
//     }
//     return err
// }
