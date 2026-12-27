package leetcode

// LeetCode #1164 - Product Price at a Given Date
//
// Each product keeps its last price change on or before 2019-08-16, and a product with no such change stays at 10.
const productPriceAtGivenDateSQL = `SELECT
	products.product_id,
	IFNULL(latest.price, 10) AS price
FROM (SELECT DISTINCT product_id FROM Products) AS products
LEFT JOIN (
	SELECT product_id, new_price AS price
	FROM Products
	WHERE (product_id, change_date) IN (
		SELECT product_id, MAX(change_date)
		FROM Products
		WHERE change_date <= '2019-08-16'
		GROUP BY product_id
	)
) AS latest
	ON products.product_id = latest.product_id`
