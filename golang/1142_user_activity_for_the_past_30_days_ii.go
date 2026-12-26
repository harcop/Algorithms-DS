package leetcode

// LeetCode #1142 - User Activity for the Past 30 Days II
//
// Sessions in the 30-day window are counted per user, and those counts are averaged.
const userActivityPast30DaysIISQL = `SELECT IFNULL(ROUND(AVG(sessions), 2), 0) AS average_sessions_per_user
FROM (
	SELECT COUNT(DISTINCT session_id) AS sessions
	FROM Activity
	WHERE activity_date BETWEEN '2019-06-28' AND '2019-07-27'
	GROUP BY user_id
) AS per_user`
