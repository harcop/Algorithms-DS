package leetcode

// LeetCode #1068 - Product Sales Analysis I
//
// Each sale is joined to its product so the product name, year, and price can be reported together.
const productSalesAnalysisISQL = `SELECT p.product_name, s.year, s.price
FROM Sales s
JOIN Product p ON s.product_id = p.product_id`
