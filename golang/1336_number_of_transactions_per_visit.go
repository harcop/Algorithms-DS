package leetcode

// LeetCode #1336 - Number of Transactions per Visit
//
// Each visit is counted by how many transactions it holds, and every count from zero through the maximum is listed.
const numberOfTransactionsPerVisitSQL = `WITH RECURSIVE visit_counts AS (
	SELECT v.user_id, v.visit_date, COUNT(t.amount) AS transactions_count
	FROM Visits AS v
	LEFT JOIN Transactions AS t
		ON v.user_id = t.user_id AND v.visit_date = t.transaction_date
	GROUP BY v.user_id, v.visit_date
),
counts AS (
	SELECT 0 AS transactions_count
	UNION ALL
	SELECT transactions_count + 1
	FROM counts
	WHERE transactions_count < (SELECT MAX(transactions_count) FROM visit_counts)
)
SELECT c.transactions_count, COUNT(v.user_id) AS visits_count
FROM counts AS c
LEFT JOIN visit_counts AS v ON c.transactions_count = v.transactions_count
GROUP BY c.transactions_count
ORDER BY c.transactions_count`
