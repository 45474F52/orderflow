package queries

var (
	getAllUserCredentialsQuery = `
	SELECT *
	FROM users_credentials
	`

	getUserCredentialsQuery = `
    SELECT *
    FROM users_credentials 
    WHERE id = $1
	`

	createUserCredentialsQuery = `
    INSERT INTO users_credentials (user_id, email, pwd_hash, phone) 
    VALUES ($1, $2, $3, $4) 
    RETURNING id
	`

	updateUserCredentialsQuery = `
	UPDATE users_credentials
	SET email = $2, pwd_hash = $3, phone = $4
	WHERE id = $1
	`

	deleteUserCredentialsQuery = `
	DELETE FROM users_credentials
	WHERE id = $1
	`

	findUserCredentialsByEmailQuery = `
	SELECT *
	FROM users_credentials
	WHERE email = $1
	`
)

func GetAllUserCredentialsQuery() string      { return getAllUserCredentialsQuery }
func GetUserCredentialsQuery() string         { return getUserCredentialsQuery }
func CreateUserCredentialsQuery() string      { return createUserCredentialsQuery }
func UpdateUserCredentialsQuery() string      { return updateUserCredentialsQuery }
func DeleteUserCredentialsQuery() string      { return deleteUserCredentialsQuery }
func FindUserCredentialsByEmailQuery() string { return findUserCredentialsByEmailQuery }
