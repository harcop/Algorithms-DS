package leetcode

// LeetCode #808 - Soup Servings
//
// Each serving is one of four mixes, and large starting amounts make serving A empty first almost certain.
func soupServings(n int) float64 {
	if n >= 4800 {
		return 1
	}
	units := (n + 24) / 25
	memo := map[[2]int]float64{}
	var serve func(a, b int) float64
	serve = func(a, b int) float64 {
		if a <= 0 && b <= 0 {
			return 0.5
		}
		if a <= 0 {
			return 1
		}
		if b <= 0 {
			return 0
		}
		key := [2]int{a, b}
		if value, ok := memo[key]; ok {
			return value
		}
		value := 0.25 * (serve(a-4, b) + serve(a-3, b-1) + serve(a-2, b-2) + serve(a-1, b-3))
		memo[key] = value
		return value
	}
	return serve(units, units)
}
