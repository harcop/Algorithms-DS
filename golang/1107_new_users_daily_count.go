package leetcode

// LeetCode #1107 - New Users Daily Count
//
// Each user's first login is found first, and only first logins within 90 days of 2019-06-30 are counted by date.
const newUsersDailyCountSQL = `SELECT login_date, COUNT(*) AS user_count
FROM (
	SELECT user_id, MIN(activity_date) AS login_date
	FROM Traffic
	WHERE activity = 'login'
	GROUP BY user_id
) first_login
WHERE DATEDIFF('2019-06-30', login_date) <= 90
GROUP BY login_date`
