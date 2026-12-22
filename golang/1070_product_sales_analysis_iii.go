package leetcode

// LeetCode #1070 - Product Sales Analysis III
//
// The earliest year of each product is found first, and every sale from that product in that year is kept.
const productSalesAnalysisIIISQL = `SELECT product_id, year AS first_year, quantity, price
FROM Sales
WHERE (product_id, year) IN (
	SELECT product_id, MIN(year)
	FROM Sales
	GROUP BY product_id
)`
