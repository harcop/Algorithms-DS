package leetcode

// LeetCode #1082 - Sales Analysis I
//
// Each seller's sales are totaled, and every seller whose total matches the maximum is kept.
const salesAnalysisISQL = `SELECT seller_id
FROM Sales
GROUP BY seller_id
HAVING SUM(price) >= ALL (
	SELECT SUM(price)
	FROM Sales
	GROUP BY seller_id
)`
