package leetcode

// LeetCode #1225 - Report Contiguous Dates
//
// Failed and succeeded days in 2019 are ranked by state, and consecutive dates collapse into one reported period.
const reportContiguousDatesSQL = `WITH days AS (
	SELECT fail_date AS day, 'failed' AS period_state
	FROM Failed
	WHERE fail_date BETWEEN '2019-01-01' AND '2019-12-31'
	UNION ALL
	SELECT success_date, 'succeeded'
	FROM Succeeded
	WHERE success_date BETWEEN '2019-01-01' AND '2019-12-31'
), grouped AS (
	SELECT
		day,
		period_state,
		SUBDATE(day, RANK() OVER (PARTITION BY period_state ORDER BY day)) AS grp
	FROM days
)
SELECT period_state, MIN(day) AS start_date, MAX(day) AS end_date
FROM grouped
GROUP BY period_state, grp
ORDER BY start_date`
