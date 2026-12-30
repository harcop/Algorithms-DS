package leetcode

// LeetCode #1241 - Number of Comments per Post
//
// Each distinct post is joined to its distinct comments, and posts with none keep a zero count.
const numberOfCommentsPerPostSQL = `SELECT p.sub_id AS post_id, COUNT(DISTINCT c.sub_id) AS number_of_comments
FROM Submissions AS p
LEFT JOIN Submissions AS c ON p.sub_id = c.parent_id
WHERE p.parent_id IS NULL
GROUP BY p.sub_id
ORDER BY post_id`
