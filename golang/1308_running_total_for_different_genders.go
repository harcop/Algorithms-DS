package leetcode

// LeetCode #1308 - Running Total for Different Genders
//
// Each gender keeps a running score by day, and the rows are ordered by gender and day.
const runningTotalForDifferentGendersSQL = `SELECT
	gender,
	day,
	SUM(score_points) OVER (PARTITION BY gender ORDER BY day) AS total
FROM Scores
ORDER BY gender, day`
