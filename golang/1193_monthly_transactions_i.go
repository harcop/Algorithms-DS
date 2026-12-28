package leetcode

// LeetCode #1193 - Monthly Transactions I
//
// Transactions are grouped by month and country, and approved rows are counted and summed separately.
const monthlyTransactionsISQL = `SELECT
	DATE_FORMAT(trans_date, '%Y-%m') AS month,
	country,
	COUNT(*) AS trans_count,
	SUM(state = 'approved') AS approved_count,
	SUM(amount) AS trans_total_amount,
	SUM(IF(state = 'approved', amount, 0)) AS approved_total_amount
FROM Transactions
GROUP BY month, country`
