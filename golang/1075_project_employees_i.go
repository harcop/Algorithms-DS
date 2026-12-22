package leetcode

// LeetCode #1075 - Project Employees I
//
// Employees are joined to their projects, and each project reports the average experience rounded to two decimals.
const projectEmployeesISQL = `SELECT project_id, ROUND(AVG(experience_years), 2) AS average_years
FROM Project
JOIN Employee USING (employee_id)
GROUP BY project_id`
