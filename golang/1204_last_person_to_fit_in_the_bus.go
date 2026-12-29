package leetcode

// LeetCode #1204 - Last Person to Fit in the Bus
//
// A running total in boarding order keeps the people whose total stays within 1000, and the last of them is returned.
const lastPersonToFitInTheBusSQL = `WITH totals AS (
	SELECT person_name, SUM(weight) OVER (ORDER BY turn) AS total
	FROM Queue
)
SELECT person_name
FROM totals
WHERE total <= 1000
ORDER BY total DESC
LIMIT 1`
