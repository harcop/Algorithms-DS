package leetcode

// LeetCode #1132 - Reported Posts II
//
// Each day's spam reports are compared with the posts that were later removed, and those daily percentages are averaged.
const reportedPostsIISQL = `WITH daily AS (
	SELECT
		COUNT(DISTINCT removals.post_id) / COUNT(DISTINCT actions.post_id) * 100 AS percent
	FROM Actions AS actions
	LEFT JOIN Removals AS removals
		ON actions.post_id = removals.post_id
	WHERE actions.extra = 'spam'
	GROUP BY actions.action_date
)
SELECT ROUND(AVG(percent), 2) AS average_daily_percent
FROM daily`
