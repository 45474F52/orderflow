package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type OrderItemsRepository struct {
	db *sql.DB
}

func NewOrderItemsRepository(db *sql.DB) *OrderItemsRepository {
	return &OrderItemsRepository{db: db}
}

func (r *OrderItemsRepository) GetAll() ([]models.OrderItem, error) {
	stmt, err := r.db.Prepare(queries.GetAllOrderItemsQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.OrderItem{}

	for rows.Next() {
		item := models.OrderItem{}
		err := rows.Scan(
			&item.Id,
			&item.OrderId,
			&item.ProductId,
			&item.Price,
			&item.Quantity,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *OrderItemsRepository) Get(id int) (*models.OrderItem, error) {
	stmt, err := r.db.Prepare(queries.GetOrderItemsQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	item := &models.OrderItem{}
	err = stmt.QueryRow(id).Scan(
		&item.Id,
		&item.OrderId,
		&item.ProductId,
		&item.Price,
		&item.Quantity,
	)
	if err != nil {
		return nil, err
	}

	return item, nil
}

func (r *OrderItemsRepository) Create(item *models.OrderItem) error {
	stmt, err := r.db.Prepare(queries.CreateOrderItemsQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	err = stmt.QueryRow(
		&item.OrderId,
		&item.ProductId,
		&item.Price,
		&item.Quantity,
	).Scan(&id)
	if err != nil {
		return err
	}

	item.Id = id

	return nil
}

func (r *OrderItemsRepository) Update(item *models.OrderItem) (int64, error) {
	stmt, err := r.db.Prepare(queries.UpdateOrderItemsQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(
		&item.Id,
		&item.Price,
		&item.Quantity,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *OrderItemsRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteOrderItemsQuery())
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
