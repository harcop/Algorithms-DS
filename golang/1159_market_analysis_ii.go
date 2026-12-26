package leetcode

// LeetCode #1159 - Market Analysis II
//
// Each seller's second sale by date is compared with that seller's favorite brand.
const marketAnalysisIISQL = `SELECT
	u.user_id AS seller_id,
	CASE
		WHEN u.favorite_brand = i.item_brand THEN 'yes'
		ELSE 'no'
	END AS 2nd_item_fav_brand
FROM Users AS u
LEFT JOIN (
	SELECT
		seller_id,
		item_id,
		RANK() OVER (PARTITION BY seller_id ORDER BY order_date) AS sale_rank
	FROM Orders
) AS ranked
	ON u.user_id = ranked.seller_id AND ranked.sale_rank = 2
LEFT JOIN Items AS i
	ON ranked.item_id = i.item_id`
