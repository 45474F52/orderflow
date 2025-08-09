package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	stmt, err := r.db.Prepare(queries.GetAllUsersQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}

	for rows.Next() {
		user := models.User{}
		err := rows.Scan(&user.Id, &user.FirstName, &user.LastName)
		if err != nil {
			fmt.Println(err)
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepository) Get(id int) (*models.User, error) {
	stmt, err := r.db.Prepare(queries.GetUserQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	user := &models.User{}
	err = stmt.QueryRow(id).Scan(&user.Id, &user.FirstName, &user.LastName)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) Create(user *models.User) error {
	stmt, err := r.db.Prepare(queries.CreateUserQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	err = stmt.QueryRow(user.FirstName, user.LastName).Scan(&id)
	if err != nil {
		return err
	}

	user.Id = id

	return nil
}

func (r *UserRepository) Update(user *models.User) (int64, error) {
	stmt, err := r.db.Prepare(queries.UpdateUserQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(user.Id, user.FirstName, user.LastName)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *UserRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteUserQuery())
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
