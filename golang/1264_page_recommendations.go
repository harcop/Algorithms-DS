package leetcode

// LeetCode #1264 - Page Recommendations
//
// Friends of user 1 contribute the pages they liked, and pages user 1 already likes are left out.
const pageRecommendationsSQL = `SELECT DISTINCT page_id AS recommended_page
FROM Likes
WHERE user_id IN (
	SELECT user1_id FROM Friendship WHERE user2_id = 1
	UNION
	SELECT user2_id FROM Friendship WHERE user1_id = 1
)
AND page_id NOT IN (SELECT page_id FROM Likes WHERE user_id = 1)`
