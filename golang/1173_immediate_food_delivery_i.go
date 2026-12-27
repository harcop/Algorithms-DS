package leetcode

// LeetCode #1173 - Immediate Food Delivery I
//
// An order is immediate when the preferred delivery date equals the order date, and that share is rounded to two decimals.
const immediateFoodDeliveryISQL = `SELECT
	ROUND(
		100 * SUM(order_date = customer_pref_delivery_date) / COUNT(*),
		2
	) AS immediate_percentage
FROM Delivery`
