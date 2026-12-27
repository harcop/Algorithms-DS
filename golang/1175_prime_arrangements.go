package leetcode

// LeetCode #1175 - Prime Arrangements
//
// Prime indices take the primes in any order, and the other indices take the remaining numbers.
func numPrimeArrangements(n int) int {
	const mod = 1_000_000_007
	primes := 0
	for value := 2; value <= n; value++ {
		if isArrangementPrime(value) {
			primes++
		}
	}
	return factorialMod(primes, mod) * factorialMod(n-primes, mod) % mod
}

func isArrangementPrime(value int) bool {
	if value < 2 {
		return false
	}
	for divisor := 2; divisor*divisor <= value; divisor++ {
		if value%divisor == 0 {
			return false
		}
	}
	return true
}

func factorialMod(n, mod int) int {
	result := 1
	for value := 2; value <= n; value++ {
		result = result * value % mod
	}
	return result
}
