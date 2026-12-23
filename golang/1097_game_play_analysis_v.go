package leetcode

// LeetCode #1097 - Game Play Analysis V
//
// Each player's first login is the install date, and day-one retention is the share of those players who return the next day.
const gamePlayAnalysisVSQL = `SELECT
	first.install_dt,
	COUNT(*) AS installs,
	ROUND(SUM(CASE WHEN activity.player_id IS NOT NULL THEN 1 ELSE 0 END) / COUNT(*), 2) AS Day1_retention
FROM (
	SELECT player_id, MIN(event_date) AS install_dt
	FROM Activity
	GROUP BY player_id
) first
LEFT JOIN Activity activity
	ON first.player_id = activity.player_id
	AND activity.event_date = DATE_ADD(first.install_dt, INTERVAL 1 DAY)
GROUP BY first.install_dt`
