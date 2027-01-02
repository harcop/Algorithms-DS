package leetcode

// LeetCode #1322 - Ads Performance
//
// Each ad's click-through rate is clicks over clicks plus views, and ads with neither action score zero.
const adsPerformanceSQL = `SELECT
	ad_id,
	ROUND(IFNULL(SUM(action = 'Clicked') / SUM(action IN ('Clicked', 'Viewed')) * 100, 0), 2) AS ctr
FROM Ads
GROUP BY ad_id
ORDER BY ctr DESC, ad_id`
