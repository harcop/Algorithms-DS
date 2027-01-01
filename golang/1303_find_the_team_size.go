package leetcode

// LeetCode #1303 - Find the Team Size
//
// Each team is counted once, and every employee joins that team total.
const findTheTeamSizeSQL = `SELECT employee_id, team_size
FROM Employee
JOIN (
	SELECT team_id, COUNT(*) AS team_size
	FROM Employee
	GROUP BY team_id
) AS teams USING (team_id)`
