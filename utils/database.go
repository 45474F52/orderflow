package utils

import (
	"database/sql"
	"fmt"
	"orderflow/helpers"

	_ "github.com/lib/pq"
)

func CreateDatabaseConnection() *sql.DB {
	user := helpers.GetConfig().Database.User
	pwd := helpers.GetConfig().Database.Password
	dbHost := helpers.GetConfig().Database.Host
	dbName := helpers.GetConfig().Database.Name
	sslMode := helpers.GetConfig().Database.SSL

	dbURI := fmt.Sprintf("host=%s user=%s dbname=%s sslmode=%s password=%s",
		dbHost, user, dbName, sslMode, pwd)

	provider := helpers.GetConfig().Database.Provider

	conn, err := sql.Open(provider, dbURI)
	if err != nil {
		fmt.Println(err)
	}

	return conn
}
