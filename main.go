package main

import (
	"fmt"
	"orderflow/repository"
	"orderflow/utils"
)

func main() {
	db := utils.CreateDatabaseConnection()
	defer db.Close()

	user_repo := repository.NewUserCredentialsRepository(db)
	users, err := user_repo.GetAll()
	if err != nil {
		panic(err)
	}
	for _, user := range users {
		fmt.Println(user)
	}
}
