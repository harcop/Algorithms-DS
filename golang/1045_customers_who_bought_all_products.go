package leetcode

// LeetCode #1045 - Customers Who Bought All Products
//
// A customer qualifies when the distinct products they bought match the size of the product list.
const customersWhoBoughtAllSQL = `SELECT customer_id
FROM Customer
GROUP BY customer_id
HAVING COUNT(DISTINCT product_key) = (SELECT COUNT(*) FROM Product)`
