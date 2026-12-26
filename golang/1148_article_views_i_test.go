package leetcode

import (
	"strings"
	"testing"
)

func TestArticleViewsISQL(t *testing.T) {
	query := strings.ToLower(articleViewsISQL)
	for _, piece := range []string{"author_id = viewer_id", "order by id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("articleViewsISQL = %q, want %q", articleViewsISQL, piece)
		}
	}
}
