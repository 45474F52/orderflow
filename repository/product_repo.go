package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetAll() ([]models.Product, error) {
	stmt, err := r.db.Prepare(queries.GetAllProductsQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []models.Product{}

	for rows.Next() {
		product := models.Product{}
		err := rows.Scan(
			&product.Id,
			&product.Alias,
			&product.Description,
			&product.Category,
			&product.Price,
			&product.Quantity,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		products = append(products, product)
	}

	return products, nil
}

func (r *ProductRepository) Get(id int) (*models.Product, error) {
	stmt, err := r.db.Prepare(queries.GetProductQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	product := &models.Product{}
	err = stmt.QueryRow(id).Scan(
		&product.Id,
		&product.Alias,
		&product.Description,
		&product.Category,
		&product.Price,
		&product.Quantity,
	)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (r *ProductRepository) Create(product *models.Product) error {
	stmt, err := r.db.Prepare(queries.CreateProductQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	err = stmt.QueryRow(
		&product.Alias,
		&product.Description,
		&product.Category,
		&product.Price,
		&product.Quantity,
	).Scan(&id)
	if err != nil {
		return err
	}

	product.Id = id

	return nil
}

func (r *ProductRepository) Update(product *models.Product) (int64, error) {
	stmt, err := r.db.Prepare(queries.UpdateProductQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(
		&product.Id,
		&product.Alias,
		&product.Description,
		&product.Category,
		&product.Price,
		&product.Quantity,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *ProductRepository) UpdatePrice(id int, price float64, reason string) error {
	stmt, err := r.db.Prepare(queries.UpdateProductPriceFuncQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id, price, reason)
	return err
}

func (r *ProductRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteProductQuery())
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
