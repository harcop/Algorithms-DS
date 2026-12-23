package leetcode

// LeetCode #1083 - Sales Analysis II
//
// Buyers are grouped with the products they bought, and a buyer stays only when S8 appears and iPhone does not.
const salesAnalysisIISQL = `SELECT buyer_id
FROM Sales
JOIN Product USING (product_id)
GROUP BY buyer_id
HAVING SUM(product_name = 'S8') > 0 AND SUM(product_name = 'iPhone') = 0`
