package leetcode

// LeetCode #1050 - Actors and Directors Who Cooperated At Least Three Times
//
// Each actor and director pair is counted, and the pairs that worked together at least three times are kept.
const actorsDirectorsSQL = `SELECT actor_id, director_id
FROM ActorDirector
GROUP BY actor_id, director_id
HAVING COUNT(*) >= 3`
