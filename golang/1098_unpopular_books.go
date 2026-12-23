package leetcode

// LeetCode #1098 - Unpopular Books
//
// Books available for at least a month are kept when their sales in the last year stay below ten copies.
const unpopularBooksSQL = `SELECT book_id, name
FROM Books
LEFT JOIN Orders USING (book_id)
WHERE available_from < '2019-05-23'
GROUP BY book_id, name
HAVING SUM(IF(dispatch_date >= '2018-06-23', quantity, 0)) < 10`
