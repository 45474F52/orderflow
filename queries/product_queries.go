package queries

var (
	getAllProductsQuery = `
	SELECT *
	FROM products
	`

	getProductQuery = `
    SELECT *
    FROM products 
    WHERE id = $1
	`

	createProductQuery = `
    INSERT INTO products (alias, description, category, price, quantity) 
    VALUES ($1, $2, $3, $4, $5) 
    RETURNING id
	`

	updateProductQuery = `
	UPDATE products
	SET alias = $2, description = $3, category = $4, price = $5, quantity = $6
	WHERE id = $1
	`

	deleteProductQuery = `
	DELETE FROM products
	WHERE id = $1
	`

	updateProductPriceFuncQuery = `
	SELECT update_product_price($1, $2, $3)
	`
)

func GetAllProductsQuery() string         { return getAllProductsQuery }
func GetProductQuery() string             { return getProductQuery }
func CreateProductQuery() string          { return createProductQuery }
func UpdateProductQuery() string          { return updateProductQuery }
func DeleteProductQuery() string          { return deleteProductQuery }
func UpdateProductPriceFuncQuery() string { return updateProductPriceFuncQuery }
