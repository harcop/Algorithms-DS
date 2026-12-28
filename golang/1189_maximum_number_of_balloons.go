package leetcode

// LeetCode #1189 - Maximum Number of Balloons
//
// The scarcest letter of "balloon" limits how many copies can be built.
func maxNumberOfBalloons(text string) int {
	count := [26]int{}
	for i := 0; i < len(text); i++ {
		count[text[i]-'a']++
	}
	return min(
		count['b'-'a'],
		count['a'-'a'],
		count['l'-'a']/2,
		count['o'-'a']/2,
		count['n'-'a'],
	)
}
