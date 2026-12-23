package leetcode

import (
	"strings"
	"testing"
)

func TestUnpopularBooksSQL(t *testing.T) {
	query := strings.ToLower(unpopularBooksSQL)
	for _, piece := range []string{"left join orders", "2019-05-23", "2018-06-23", "< 10"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("unpopularBooksSQL = %q, want %q", unpopularBooksSQL, piece)
		}
	}
}
