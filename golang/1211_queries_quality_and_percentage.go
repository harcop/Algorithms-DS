package leetcode

// LeetCode #1211 - Queries Quality and Percentage
//
// Each named query averages its rating-to-position ratio and its share of ratings below 3, both rounded to two decimals.
const queriesQualityAndPercentageSQL = `SELECT
	query_name,
	ROUND(AVG(rating / position), 2) AS quality,
	ROUND(100 * AVG(rating < 3), 2) AS poor_query_percentage
FROM Queries
WHERE query_name IS NOT NULL
GROUP BY query_name`
