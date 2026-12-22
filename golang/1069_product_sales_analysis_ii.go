package leetcode

// LeetCode #1069 - Product Sales Analysis II
//
// Sales are grouped by product, and the quantities sold for each product are added.
const productSalesAnalysisIISQL = `SELECT product_id, SUM(quantity) AS total_quantity
FROM Sales
GROUP BY product_id`
