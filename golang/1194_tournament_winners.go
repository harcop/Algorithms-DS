package leetcode

// LeetCode #1194 - Tournament Winners
//
// Both sides of every match are summed per player, and each group keeps its top scorer with the lowest player id breaking ties.
const tournamentWinnersSQL = `WITH scores AS (
	SELECT first_player AS player_id, first_score AS score FROM Matches
	UNION ALL
	SELECT second_player AS player_id, second_score AS score FROM Matches
),
ranked AS (
	SELECT
		p.group_id,
		p.player_id,
		ROW_NUMBER() OVER (
			PARTITION BY p.group_id
			ORDER BY COALESCE(SUM(s.score), 0) DESC, p.player_id
		) AS ranking
	FROM Players AS p
	LEFT JOIN scores AS s ON p.player_id = s.player_id
	GROUP BY p.group_id, p.player_id
)
SELECT group_id, player_id
FROM ranked
WHERE ranking = 1`
