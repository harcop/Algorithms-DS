package leetcode

// LeetCode #1148 - Article Views I
//
// Authors who viewed their own articles are listed once, in id order.
const articleViewsISQL = `SELECT DISTINCT author_id AS id
FROM Views
WHERE author_id = viewer_id
ORDER BY id`
