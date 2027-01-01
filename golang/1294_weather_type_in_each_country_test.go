package leetcode

import (
	"strings"
	"testing"
)

func TestWeatherTypeInEachCountrySQL(t *testing.T) {
	query := strings.ToLower(weatherTypeInEachCountrySQL)
	for _, piece := range []string{"2019-11", "weather_type", "'cold'", "'hot'", "'warm'"} {
		if !strings.Contains(query, piece) {
			t.Fatalf("weatherTypeInEachCountrySQL = %q, want %q", weatherTypeInEachCountrySQL, piece)
		}
	}
}
