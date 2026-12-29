package leetcode

// LeetCode #1212 - Team Scores in Football Tournament
//
// Each team collects three points for a win and one for a draw in every match it played, and teams with no matches keep zero.
const teamScoresInFootballTournamentSQL = `SELECT
	t.team_id,
	t.team_name,
	COALESCE(SUM(
		CASE
			WHEN t.team_id = m.host_team AND m.host_goals > m.guest_goals THEN 3
			WHEN t.team_id = m.guest_team AND m.guest_goals > m.host_goals THEN 3
			WHEN m.host_goals = m.guest_goals THEN 1
			ELSE 0
		END
	), 0) AS num_points
FROM Teams AS t
LEFT JOIN Matches AS m ON t.team_id = m.host_team OR t.team_id = m.guest_team
GROUP BY t.team_id, t.team_name
ORDER BY num_points DESC, t.team_id`
