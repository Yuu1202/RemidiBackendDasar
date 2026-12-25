package repository

import (
	"context"
	"database/sql"
	"errors"

	"toko-mini/internal/model"
)

var (
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrOrderNotFound     = errors.New("pesanan tidak ditemukan")
	ErrInsufficientStock = errors.New("stok produk tidak mencukupi")
)

type StoreRepository struct {
	db *sql.DB
}

func NewStoreRepository(db *sql.DB) *StoreRepository {
	return &StoreRepository{db: db}
}

func (r *StoreRepository) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, price, stock, created_at FROM products ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *StoreRepository) GetOrderByID(ctx context.Context, id int) (model.Order, error) {
	var o model.Order
	err := r.db.QueryRowContext(ctx, `SELECT id, product_id, quantity, total_price, created_at FROM orders WHERE id = $1`,
		id).Scan(&o.ID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}

	if err != nil {
		return model.Order{}, err
	}
	return o, nil
}

func (r *StoreRepository) CreateOrder(ctx context.Context, productID, quantity int) (model.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Order{}, err
	}
	defer tx.Rollback()

	var price, stock int
	err = tx.QueryRowContext(ctx,
		`SELECT price, stock FROM products WHERE id = $1 FOR UPDATE`,
		productID,
	).Scan(&price, &stock)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Order{}, ErrProductNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	if stock < quantity {
		return model.Order{}, ErrInsufficientStock
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE products SET stock = stock - $1 WHERE id = $2`,
		quantity, productID,
	)
	if err != nil {
		return model.Order{}, err
	}

	totalPrice := price * quantity
	var order model.Order
	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders (product_id, quantity, total_price)
		 VALUES ($1, $2, $3)
		 RETURNING id, product_id, quantity, total_price, created_at`,
		productID, quantity, totalPrice,
	).Scan(&order.ID, &order.ProductID, &order.Quantity, &order.TotalPrice, &order.CreatedAt)
	if err != nil {
		return model.Order{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, err
	}
	return order, nil
}
