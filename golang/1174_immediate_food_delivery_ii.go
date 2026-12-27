package leetcode

// LeetCode #1174 - Immediate Food Delivery II
//
// Only each customer's first order is counted, and the share of those first orders that are immediate is rounded to two decimals.
const immediateFoodDeliveryIISQL = `SELECT
	ROUND(
		100 * SUM(order_date = customer_pref_delivery_date) / COUNT(*),
		2
	) AS immediate_percentage
FROM Delivery
WHERE (customer_id, order_date) IN (
	SELECT customer_id, MIN(order_date)
	FROM Delivery
	GROUP BY customer_id
)`
