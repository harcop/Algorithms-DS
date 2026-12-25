package leetcode

// LeetCode #1126 - Active Businesses
//
// Each event type is averaged first, and a business is kept when more than one of its events beats that average.
const activeBusinessesSQL = `SELECT business_id
FROM Events AS e
JOIN (
	SELECT event_type, AVG(occurrences) AS average_occurrences
	FROM Events
	GROUP BY event_type
) AS averages
	ON e.event_type = averages.event_type
WHERE e.occurrences > averages.average_occurrences
GROUP BY business_id
HAVING COUNT(*) > 1`
