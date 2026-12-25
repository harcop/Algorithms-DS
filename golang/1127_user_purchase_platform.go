package leetcode

// LeetCode #1127 - User Purchase Platform
//
// Each user-day is labeled desktop, mobile, or both, and every date still reports all three platforms.
const userPurchasePlatformSQL = `WITH platforms AS (
	SELECT DISTINCT spend_date, 'desktop' AS platform FROM Spending
	UNION
	SELECT DISTINCT spend_date, 'mobile' FROM Spending
	UNION
	SELECT DISTINCT spend_date, 'both' FROM Spending
),
user_day AS (
	SELECT
		user_id,
		spend_date,
		SUM(amount) AS amount,
		IF(COUNT(platform) = 1, MIN(platform), 'both') AS platform
	FROM Spending
	GROUP BY user_id, spend_date
)
SELECT
	p.spend_date,
	p.platform,
	IFNULL(SUM(u.amount), 0) AS total_amount,
	COUNT(u.user_id) AS total_users
FROM platforms AS p
LEFT JOIN user_day AS u
	ON p.spend_date = u.spend_date AND p.platform = u.platform
GROUP BY p.spend_date, p.platform`
