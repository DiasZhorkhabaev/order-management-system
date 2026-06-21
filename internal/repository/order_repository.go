package repository

import (
	"database/sql"

	"order-management-system/internal/models"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		DB: db,
	}
}

func (r *OrderRepository) Create(
	order *models.Order,
) error {

	query := `
		INSERT INTO orders
		(customer_name, product_name, quantity, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.DB.QueryRow(
		query,
		order.CustomerName,
		order.ProductName,
		order.Quantity,
		order.Status,
	).Scan(&order.ID)

	return err
}

func (r *OrderRepository) GetAll() ([]models.Order, error) {

	query := `
		SELECT
			id,
			customer_name,
			product_name,
			quantity,
			status,
			created_at
		FROM orders
	`

	rows, err := r.DB.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var orders []models.Order

	for rows.Next() {

		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.CustomerName,
			&order.ProductName,
			&order.Quantity,
			&order.Status,
			&order.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		orders = append(
			orders,
			order,
		)
	}

	return orders, nil
}

func (r *OrderRepository) GetByID(id int) (*models.Order, error) {

	query := `
		SELECT
			id,
			customer_name,
			product_name,
			quantity,
			status,
			created_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order

	err := r.DB.QueryRow(
		query,
		id,
	).Scan(
		&order.ID,
		&order.CustomerName,
		&order.ProductName,
		&order.Quantity,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *OrderRepository) UpdateStatus(
	orderID int,
	status string,
) error {

	tx, err := r.DB.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(
		`
		UPDATE orders
		SET status = $1
		WHERE id = $2
		`,
		status,
		orderID,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`
		INSERT INTO order_history
		(order_id, status)
		VALUES ($1, $2)
		`,
		orderID,
		status,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *OrderRepository) Delete(
	id int,
) error {

	tx, err := r.DB.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(
		"DELETE FROM order_history WHERE order_id = $1",
		id,
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"DELETE FROM orders WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}
