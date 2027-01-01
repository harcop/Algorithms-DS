package leetcode

// LeetCode #1294 - Weather Type in Each Country
//
// November readings are averaged for each country, and the average is labeled Cold, Warm, or Hot.
const weatherTypeInEachCountrySQL = `SELECT
	country_name,
	CASE
		WHEN AVG(weather_state) <= 15 THEN 'Cold'
		WHEN AVG(weather_state) >= 25 THEN 'Hot'
		ELSE 'Warm'
	END AS weather_type
FROM Countries
JOIN Weather USING (country_id)
WHERE day BETWEEN '2019-11-01' AND '2019-11-30'
GROUP BY country_id, country_name`
