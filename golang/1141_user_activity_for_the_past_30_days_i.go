package leetcode

// LeetCode #1141 - User Activity for the Past 30 Days I
//
// Each day in the 30-day window counts its distinct active users, and days with no activity are left out.
const userActivityPast30DaysISQL = `SELECT activity_date AS day, COUNT(DISTINCT user_id) AS active_users
FROM Activity
WHERE activity_date BETWEEN '2019-06-28' AND '2019-07-27'
GROUP BY activity_date`
