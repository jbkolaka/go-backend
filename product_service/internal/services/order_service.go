package services

import (
	"database/sql"
	"fmt"
	"time"

	"product_service/internal/models"
)

type OrderService struct {
	DB             *sql.DB
	ProductService *ProductService
}

func NewOrderService(db *sql.DB, productService *ProductService) *OrderService {
	return &OrderService{
		DB:             db,
		ProductService: productService,
	}
}

// CreateOrder creates a new order (for product service to handle orders)
func (s *OrderService) CreateOrder(userID int64, items []models.CreateOrderItem) (*models.Order, error) {
	// This would normally be handled by order service
	// For product service, we'll implement a simple version
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	var totalPrice float64
	var orderItems []models.OrderItem

	for _, item := range items {
		product, err := s.ProductService.GetProduct(item.ProductID, userID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %v", err)
		}

		if product.Quantity < item.Quantity {
			return nil, fmt.Errorf("insufficient quantity for product %d", item.ProductID)
		}

		subtotal := product.Price * float64(item.Quantity)
		totalPrice += subtotal

		orderItems = append(orderItems, models.OrderItem{
			ProductID:   item.ProductID,
			ProductName: product.Name,
			Quantity:    item.Quantity,
			Price:       product.Price,
			Subtotal:    subtotal,
		})
	}

	now := time.Now()
	result, err := tx.Exec(
		"INSERT INTO orders (user_id, total_price, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		userID, totalPrice, "pending", now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get order ID: %v", err)
	}

	for _, item := range orderItems {
		_, err := tx.Exec(
			"INSERT INTO order_items (order_id, product_id, product_name, quantity, price, subtotal) VALUES (?, ?, ?, ?, ?, ?)",
			orderID, item.ProductID, item.ProductName, item.Quantity, item.Price, item.Subtotal,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return s.GetOrder(orderID, userID)
}

func (s *OrderService) GetOrder(orderID, userID int64) (*models.Order, error) {
	var order models.Order
	err := s.DB.QueryRow(
		"SELECT id, user_id, total_price, status, payment_id, created_at, updated_at FROM orders WHERE id = ? AND user_id = ?",
		orderID, userID,
	).Scan(
		&order.ID, &order.UserID, &order.TotalPrice, &order.Status,
		&order.PaymentID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %v", err)
	}

	items, err := s.GetOrderItems(orderID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return &order, nil
}

func (s *OrderService) GetOrderItems(orderID int64) ([]models.OrderItem, error) {
	rows, err := s.DB.Query(
		"SELECT id, order_id, product_id, product_name, quantity, price, subtotal FROM order_items WHERE order_id = ?",
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %v", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.ProductName,
			&item.Quantity, &item.Price, &item.Subtotal,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %v", err)
		}
		items = append(items, item)
	}

	return items, nil
}

func (s *OrderService) GetOrders(userID int64) ([]models.Order, error) {
	rows, err := s.DB.Query(
		"SELECT id, user_id, total_price, status, payment_id, created_at, updated_at FROM orders WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %v", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID, &order.UserID, &order.TotalPrice, &order.Status,
			&order.PaymentID, &order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %v", err)
		}
		orders = append(orders, order)
	}

	return orders, nil
}

func (s *OrderService) UpdateOrderStatus(orderID, userID int64, status string) (*models.Order, error) {
	query := "UPDATE orders SET status = ?, updated_at = ? WHERE id = ? AND user_id = ?"
	_, err := s.DB.Exec(query, status, time.Now(), orderID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update order status: %v", err)
	}

	return s.GetOrder(orderID, userID)
}
