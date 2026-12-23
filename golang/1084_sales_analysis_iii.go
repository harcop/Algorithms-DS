package leetcode

// LeetCode #1084 - Sales Analysis III
//
// A product is kept when its earliest and latest sales both fall inside the first quarter of 2019.
const salesAnalysisIIISQL = `SELECT product_id, product_name
FROM Product
WHERE product_id IN (
	SELECT product_id
	FROM Sales
	GROUP BY product_id
	HAVING MIN(sale_date) >= '2019-01-01' AND MAX(sale_date) <= '2019-03-31'
)`
