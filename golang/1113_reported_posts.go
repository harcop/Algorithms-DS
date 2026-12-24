package leetcode

// LeetCode #1113 - Reported Posts
//
// Yesterday's reports are grouped by reason, and each post is counted once for that reason.
const reportedPostsSQL = `SELECT extra AS report_reason, COUNT(DISTINCT post_id) AS report_count
FROM Actions
WHERE action_date = '2019-07-04' AND action = 'report'
GROUP BY extra`
