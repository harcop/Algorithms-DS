package leetcode

import (
	"strings"
	"testing"
)

func TestTeamScoresInFootballTournamentSQL(t *testing.T) {
	query := strings.ToLower(teamScoresInFootballTournamentSQL)
	for _, piece := range []string{"left join matches", "num_points", "order by num_points desc, t.team_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("teamScoresInFootballTournamentSQL = %q, want %q", teamScoresInFootballTournamentSQL, piece)
		}
	}
}
