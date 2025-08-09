package queries

var (
	getAllUsersQuery = `
	SELECT *
	FROM users
	`

	getUserQuery = `
    SELECT (id, first_name, last_name)
    FROM users 
    WHERE id = $1
	`

	createUserQuery = `
    INSERT INTO users (first_name, last_name) 
    VALUES ($1, $2) 
    RETURNING id
	`

	updateUserQuery = `
	UPDATE users
	SET first_name = $2, last_name = $3
	WHERE id = $1
	`

	deleteUserQuery = `
	DELETE FROM users
	WHERE id = $1
	`
)

func GetAllUsersQuery() string { return getAllUsersQuery }
func GetUserQuery() string     { return getUserQuery }
func CreateUserQuery() string  { return createUserQuery }
func UpdateUserQuery() string  { return updateUserQuery }
func DeleteUserQuery() string  { return deleteUserQuery }
