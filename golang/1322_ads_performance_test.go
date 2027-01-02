package leetcode

import (
	"strings"
	"testing"
)

func TestAdsPerformanceSQL(t *testing.T) {
	query := strings.ToLower(adsPerformanceSQL)
	for _, piece := range []string{"clicked", "viewed", "as ctr", "order by ctr desc, ad_id"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("adsPerformanceSQL = %q, want %q", adsPerformanceSQL, piece)
		}
	}
}
