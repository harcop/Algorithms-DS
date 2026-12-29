package leetcode

// LeetCode #1205 - Monthly Transactions II
//
// Chargebacks are added as their own rows in the month they happen, and each month and country sums approved and chargeback rows.
const monthlyTransactionsIISQL = `WITH events AS (
	SELECT id, country, state, amount, trans_date
	FROM Transactions
	UNION ALL
	SELECT t.id, t.country, 'chargeback', t.amount, c.trans_date
	FROM Transactions AS t
	JOIN Chargebacks AS c ON t.id = c.trans_id
)
SELECT
	DATE_FORMAT(trans_date, '%Y-%m') AS month,
	country,
	SUM(state = 'approved') AS approved_count,
	SUM(IF(state = 'approved', amount, 0)) AS approved_amount,
	SUM(state = 'chargeback') AS chargeback_count,
	SUM(IF(state = 'chargeback', amount, 0)) AS chargeback_amount
FROM events
GROUP BY month, country
HAVING approved_count > 0 OR chargeback_count > 0`
