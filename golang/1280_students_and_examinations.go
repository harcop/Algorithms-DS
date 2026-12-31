package leetcode

// LeetCode #1280 - Students and Examinations
//
// Every student is paired with every subject, and the matching exam rows are counted, including zeros.
const studentsAndExaminationsSQL = `SELECT student_id, student_name, subject_name, COUNT(e.student_id) AS attended_exams
FROM Students
JOIN Subjects
LEFT JOIN Examinations AS e USING (student_id, subject_name)
GROUP BY student_id, student_name, subject_name
ORDER BY student_id, subject_name`
