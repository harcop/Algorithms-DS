package leetcode

import (
	"strings"
	"testing"
)

func TestArticleViewsIISQL(t *testing.T) {
	query := strings.ToLower(articleViewsIISQL)
	for _, piece := range []string{"count(distinct article_id) > 1", "group by viewer_id, view_date", "order by id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("articleViewsIISQL = %q, want %q", articleViewsIISQL, piece)
		}
	}
}
