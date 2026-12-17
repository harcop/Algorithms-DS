package leetcode

// LeetCode #984 - String Without AAA or BBB
//
// The letter that is still more plentiful is written next, unless that would make three in a row.
func strWithout3a3b(a int, b int) string {
	letters := make([]byte, 0, a+b)
	for a > 0 || b > 0 {
		writeA := a >= b
		if n := len(letters); n >= 2 && letters[n-1] == letters[n-2] {
			writeA = letters[n-1] != 'a'
		}
		if writeA {
			letters = append(letters, 'a')
			a--
			continue
		}
		letters = append(letters, 'b')
		b--
	}
	return string(letters)
}
