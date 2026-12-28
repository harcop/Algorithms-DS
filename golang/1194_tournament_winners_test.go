package leetcode

import (
	"strings"
	"testing"
)

func TestTournamentWinnersSQL(t *testing.T) {
	query := strings.ToLower(tournamentWinnersSQL)
	for _, piece := range []string{"union all", "partition by p.group_id", "desc, p.player_id", "where ranking = 1"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("tournamentWinnersSQL = %q, want %q", tournamentWinnersSQL, piece)
		}
	}
}
