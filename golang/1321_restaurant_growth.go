package leetcode

// LeetCode #1321 - Restaurant Growth
//
// Daily totals keep a seven-day moving sum and average, and the first six days are left out.
const restaurantGrowthSQL = `SELECT
	visited_on,
	SUM(amount) OVER (ORDER BY visited_on ROWS BETWEEN 6 PRECEDING AND CURRENT ROW) AS amount,
	ROUND(AVG(amount) OVER (ORDER BY visited_on ROWS BETWEEN 6 PRECEDING AND CURRENT ROW), 2) AS average_amount
FROM (
	SELECT visited_on, SUM(amount) AS amount
	FROM Customer
	GROUP BY visited_on
) AS daily
WHERE visited_on >= (
	SELECT DATE_ADD(MIN(visited_on), INTERVAL 6 DAY)
	FROM Customer
)
ORDER BY visited_on`
