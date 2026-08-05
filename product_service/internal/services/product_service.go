package services

import (
	"database/sql"
	"fmt"
	"time"

	"product_service/internal/models"
)

type ProductService struct {
	DB *sql.DB
}

func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{DB: db}
}

func (s *ProductService) CreateProduct(userID int64, name, description string, price float64, quantity int) (*models.Product, error) {
	query := `INSERT INTO products (name, description, price, quantity, user_id, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := s.DB.Exec(query, name, description, price, quantity, userID, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get product id: %v", err)
	}

	return s.GetProduct(id, userID)
}

func (s *ProductService) GetProducts(userID int64) ([]models.Product, error) {
	rows, err := s.DB.Query("SELECT id, name, description, price, quantity, user_id, created_at, updated_at FROM products WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %v", err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.UserID, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %v", err)
		}
		products = append(products, p)
	}

	return products, nil
}

func (s *ProductService) GetProduct(id, userID int64) (*models.Product, error) {
	var p models.Product
	err := s.DB.QueryRow("SELECT id, name, description, price, quantity, user_id, created_at, updated_at FROM products WHERE id = ? AND user_id = ?", id, userID).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.UserID, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %v", err)
	}

	return &p, nil
}

func (s *ProductService) GetProductForOrder(productID int64) (*models.Product, error) {
	var p models.Product
	err := s.DB.QueryRow("SELECT id, name, description, price, quantity FROM products WHERE id = ?", productID).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %v", err)
	}

	return &p, nil
}

func (s *ProductService) UpdateProduct(id, userID int64, name, description string, price float64, quantity int) (*models.Product, error) {
	query := `UPDATE products SET name = ?, description = ?, price = ?, quantity = ?, updated_at = ? WHERE id = ? AND user_id = ?`
	_, err := s.DB.Exec(query, name, description, price, quantity, time.Now(), id, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %v", err)
	}

	return s.GetProduct(id, userID)
}

func (s *ProductService) DeleteProduct(id, userID int64) error {
	result, err := s.DB.Exec("DELETE FROM products WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete product: %v", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	if rows == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

func (s *ProductService) UpdateStock(productID int64, quantity int) error {
	query := `UPDATE products SET quantity = ?, updated_at = ? WHERE id = ?`
	_, err := s.DB.Exec(query, quantity, time.Now(), productID)
	if err != nil {
		return fmt.Errorf("failed to update stock: %v", err)
	}
	return nil
}
