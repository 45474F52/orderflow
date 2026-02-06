package repository

import (
	"database/sql"
	"fmt"
	"orderflow/models"
	"orderflow/queries"
)

type UserCredentialsRepository struct {
	db *sql.DB
}

func NewUserCredentialsRepository(db *sql.DB) *UserCredentialsRepository {
	return &UserCredentialsRepository{db: db}
}

func (r *UserCredentialsRepository) GetAll() ([]models.UserCredentials, error) {
	stmt, err := r.db.Prepare(queries.GetAllUserCredentialsQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	credentialsList := []models.UserCredentials{}

	for rows.Next() {
		credentials := models.UserCredentials{}
		err := rows.Scan(
			&credentials.Id,
			&credentials.UserId,
			&credentials.Email,
			&credentials.PwdHash,
			&credentials.Phone,
			&credentials.RegistrationDate,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		credentialsList = append(credentialsList, credentials)
	}

	return credentialsList, nil
}

func (r *UserCredentialsRepository) Get(id int) (*models.UserCredentials, error) {
	stmt, err := r.db.Prepare(queries.GetUserCredentialsQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	credentials := &models.UserCredentials{}
	err = stmt.QueryRow(id).Scan(
		&credentials.Id,
		&credentials.UserId,
		&credentials.Email,
		&credentials.PwdHash,
		&credentials.Phone,
		&credentials.RegistrationDate,
	)
	if err != nil {
		return nil, err
	}

	return credentials, nil
}

func (r *UserCredentialsRepository) Create(credentials *models.UserCredentials) error {
	stmt, err := r.db.Prepare(queries.CreateUserCredentialsQuery())
	if err != nil {
		return err
	}
	defer stmt.Close()

	var id int
	err = stmt.QueryRow(
		credentials.UserId, credentials.Email, credentials.PwdHash, credentials.Phone).
		Scan(&id)
	if err != nil {
		return err
	}

	credentials.Id = id

	return nil
}

func (r *UserCredentialsRepository) Update(credentials *models.UserCredentials) (int64, error) {
	stmt, err := r.db.Prepare(queries.UpdateUserCredentialsQuery())
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(
		credentials.Id, credentials.Email, credentials.PwdHash, credentials.Phone)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func (r *UserCredentialsRepository) Delete(id int) (int64, error) {
	stmt, err := r.db.Prepare(queries.DeleteUserCredentialsQuery())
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

func (r *UserCredentialsRepository) FindByEmail(email string, ignoreErrNoRows bool) (*models.UserCredentials, error) {
	stmt, err := r.db.Prepare(queries.FindUserCredentialsByEmailQuery())
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	credentials := &models.UserCredentials{}
	err = stmt.QueryRow(email).Scan(
		&credentials.Id,
		&credentials.UserId,
		&credentials.Email,
		&credentials.PwdHash,
		&credentials.Phone,
		&credentials.RegistrationDate,
	)
	if err != nil && !(err == sql.ErrNoRows && ignoreErrNoRows) {
		return nil, err
	}
	return credentials, nil
}
