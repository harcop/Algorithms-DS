package leetcode

// LeetCode #1076 - Project Employees II
//
// Each project is counted, and a project is kept when its headcount is at least as large as every other project.
const projectEmployeesIISQL = `SELECT project_id
FROM Project
GROUP BY project_id
HAVING COUNT(*) >= ALL (
	SELECT COUNT(*)
	FROM Project
	GROUP BY project_id
)`
