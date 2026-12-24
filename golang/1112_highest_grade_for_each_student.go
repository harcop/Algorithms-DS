package leetcode

// LeetCode #1112 - Highest Grade For Each Student
//
// Each student keeps the highest grade, and a tie is broken by the smallest course id.
const highestGradeForEachStudentSQL = `SELECT student_id, MIN(course_id) AS course_id, grade
FROM Enrollments
WHERE (student_id, grade) IN (
	SELECT student_id, MAX(grade)
	FROM Enrollments
	GROUP BY student_id
)
GROUP BY student_id, grade
ORDER BY student_id`
