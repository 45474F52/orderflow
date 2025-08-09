package queries

var (
	getAllProductPricesQuery = `
	SELECT *
	FROM product_prices
	`

	getProductPricesQuery = `
    SELECT *
    FROM product_prices 
    WHERE id = $1
	`

	createProductPricesQuery = `
    INSERT INTO product_prices (product_id, price, effective_from, effective_to, reason) 
    VALUES ($1, $2, $3, $4, $5) 
    RETURNING id
	`

	updateProductPricesQuery = `
	UPDATE product_prices
	SET price = $2, effective_from = $3, effective_to = $4, reason = $5
	WHERE id = $1
	`

	deleteProductPricesQuery = `
	DELETE FROM product_prices
	WHERE id = $1
	`
)

func GetAllProductPricesQuery() string { return getAllProductPricesQuery }
func GetProductPricesQuery() string    { return getProductPricesQuery }
func CreateProductPricesQuery() string { return createProductPricesQuery }
func UpdateProductPricesQuery() string { return updateProductPricesQuery }
func DeleteProductPricesQuery() string { return deleteProductPricesQuery }
