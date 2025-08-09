package queries

var (
	getAllOrdersQuery = `
	SELECT *
	FROM orders
	`

	getOrderQuery = `
    SELECT *
    FROM orders 
    WHERE id = $1
	`

	createOrderQuery = `
    INSERT INTO orders (user_id, total_amount, status, description) 
    VALUES ($1, $2, $3, $4) 
    RETURNING id
	`

	updateOrderQuery = `
	UPDATE orders
	SET total_amount = $2, status = $3, description = $4
	WHERE id = $1
	`

	deleteOrderQuery = `
	DELETE FROM orders
	WHERE id = $1
	`
)

func GetAllOrdersQuery() string { return getAllOrdersQuery }
func GetOrderQuery() string     { return getOrderQuery }
func CreateOrderQuery() string  { return createOrderQuery }
func UpdateOrderQuery() string  { return updateOrderQuery }
func DeleteOrderQuery() string  { return deleteOrderQuery }
