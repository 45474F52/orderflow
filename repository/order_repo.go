package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) GetAll() ([]models.Order, error) {
	stmt, err := r.db.Prepare(queries.GetAllOrdersQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.Order{}

	for rows.Next() {
		order := models.Order{}
		err := rows.Scan(
			&order.Id,
			&order.UserId,
			&order.OrderDate,
			&order.TotalAmount,
			&order.Status,
			&order.Description,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		orders = append(orders, order)
	}

	return orders, nil
}

func (r *OrderRepository) Get(id int) (*models.Order, error) {
	stmt, err := r.db.Prepare(queries.GetOrderQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	order := &models.Order{}
	err = stmt.QueryRow(id).Scan(
		&order.Id,
		&order.UserId,
		&order.OrderDate,
		&order.TotalAmount,
		&order.Status,
		&order.Description,
	)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (r *OrderRepository) Create(order *models.Order) error {
	stmt, err := r.db.Prepare(queries.CreateOrderQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	err = stmt.QueryRow(
		&order.UserId,
		&order.TotalAmount,
		&order.Status,
		&order.Description,
	).Scan(&id)
	if err != nil {
		return err
	}

	order.Id = id

	return nil
}

func (r *OrderRepository) Update(order *models.Order) (int64, error) {
	stmt, err := r.db.Prepare(queries.UpdateOrderQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(
		&order.Id,
		&order.TotalAmount,
		&order.Status,
		&order.Description,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *OrderRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteOrderQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
