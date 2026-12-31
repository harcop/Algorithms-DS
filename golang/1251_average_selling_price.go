package leetcode

// LeetCode #1251 - Average Selling Price
//
// Each product joins the sales that fall inside its price windows, and unsold products keep an average of zero.
const averageSellingPriceSQL = `SELECT
	p.product_id,
	IFNULL(ROUND(SUM(price * units) / SUM(units), 2), 0) AS average_price
FROM Prices AS p
LEFT JOIN UnitsSold AS u
	ON p.product_id = u.product_id AND purchase_date BETWEEN start_date AND end_date
GROUP BY p.product_id`
