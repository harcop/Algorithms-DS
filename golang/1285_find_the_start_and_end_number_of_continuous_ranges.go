package leetcode

// LeetCode #1285 - Find the Start and End Number of Continuous Ranges
//
// Consecutive ids share the same offset from their row number, so each offset group is one continuous range.
const findTheStartAndEndNumberOfContinuousRangesSQL = `SELECT MIN(log_id) AS start_id, MAX(log_id) AS end_id
FROM (
	SELECT log_id, log_id - ROW_NUMBER() OVER (ORDER BY log_id) AS grp
	FROM Logs
) AS ranges
GROUP BY grp
ORDER BY start_id`
