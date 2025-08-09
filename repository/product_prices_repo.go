package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type ProductPricesRepository struct {
	db *sql.DB
}

func NewProductPricesRepository(db *sql.DB) *ProductPricesRepository {
	return &ProductPricesRepository{db: db}
}

func (r *ProductPricesRepository) GetAll() ([]models.ProductPrice, error) {
	stmt, err := r.db.Prepare(queries.GetAllProductPricesQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prices := []models.ProductPrice{}

	for rows.Next() {
		price := models.ProductPrice{}
		err := rows.Scan(
			&price.Id,
			&price.ProductId,
			&price.Price,
			&price.EffectiveFrom,
			&price.EffectiveTo,
			&price.Reason,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		prices = append(prices, price)
	}

	return prices, nil
}

func (r *ProductPricesRepository) Get(id int) (*models.ProductPrice, error) {
	stmt, err := r.db.Prepare(queries.GetProductPricesQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	price := &models.ProductPrice{}
	err = stmt.QueryRow(id).Scan(
		&price.Id,
		&price.ProductId,
		&price.Price,
		&price.EffectiveFrom,
		&price.EffectiveTo,
		&price.Reason,
	)
	if err != nil {
		return nil, err
	}

	return price, nil
}

func (r *ProductPricesRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteProductPricesQuery())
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
