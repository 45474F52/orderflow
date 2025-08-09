package queries

var (
	getAllOrderItemsQuery = `
	SELECT *
	FROM order_items
	`

	getOrderItemsQuery = `
    SELECT *
    FROM order_items 
    WHERE id = $1
	`

	createOrderItemsQuery = `
    INSERT INTO order_items (order_id, product_id, price, quantity) 
    VALUES ($1, $2, $3, $4) 
    RETURNING id
	`

	updateOrderItemsQuery = `
	UPDATE order_items
	SET price = $2, quantity = $3
	WHERE id = $1
	`

	deleteOrderItemsQuery = `
	DELETE FROM order_items
	WHERE id = $1
	`
)

func GetAllOrderItemsQuery() string { return getAllOrderItemsQuery }
func GetOrderItemsQuery() string    { return getOrderItemsQuery }
func CreateOrderItemsQuery() string { return createOrderItemsQuery }
func UpdateOrderItemsQuery() string { return updateOrderItemsQuery }
func DeleteOrderItemsQuery() string { return deleteOrderItemsQuery }
