package leetcode

// LeetCode #1327 - List the Products Ordered in a Period
//
// February 2020 orders are summed by product, and only products with at least 100 units stay in the result.
const listTheProductsOrderedInAPeriodSQL = `SELECT p.product_name, SUM(o.unit) AS unit
FROM Products AS p
JOIN Orders AS o ON p.product_id = o.product_id
WHERE o.order_date BETWEEN '2020-02-01' AND '2020-02-29'
GROUP BY p.product_id, p.product_name
HAVING SUM(o.unit) >= 100`
