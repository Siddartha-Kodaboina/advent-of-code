// Package aocmath provides mathematical utilities for Advent of Code puzzles.
package aocmath

// GCD returns the greatest common divisor of a and b.
func GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of a and b.
func LCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return Abs(a*b) / GCD(a, b)
}

// LCMSlice returns the LCM of all numbers in a slice.
func LCMSlice(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	result := nums[0]
	for _, n := range nums[1:] {
		result = LCM(result, n)
	}
	return result
}

// GCDSlice returns the GCD of all numbers in a slice.
func GCDSlice(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	result := nums[0]
	for _, n := range nums[1:] {
		result = GCD(result, n)
	}
	return result
}

// Abs returns the absolute value of n.
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Sign returns -1, 0, or 1 depending on the sign of n.
func Sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

// Clamp constrains n to the range [lo, hi].
func Clamp(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

// Min returns the minimum of two integers.
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers.
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Pow returns base^exp for non-negative exp.
func Pow(base, exp int) int {
	if exp < 0 {
		panic("Pow: negative exponent")
	}
	result := 1
	for exp > 0 {
		if exp&1 == 1 {
			result *= base
		}
		base *= base
		exp >>= 1
	}
	return result
}

// ModPow returns (base^exp) % mod.
func ModPow(base, exp, mod int) int {
	if exp < 0 {
		panic("ModPow: negative exponent")
	}
	if mod <= 0 {
		panic("ModPow: mod must be positive")
	}
	result := 1
	base = base % mod
	for exp > 0 {
		if exp&1 == 1 {
			result = (result * base) % mod
		}
		exp >>= 1
		base = (base * base) % mod
	}
	return result
}

// Mod performs modulo that handles negative numbers correctly.
// Unlike %, this always returns a non-negative result.
func Mod(a, m int) int {
	return ((a % m) + m) % m
}

// IsPrime checks if n is a prime number.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Factors returns all factors of n.
func Factors(n int) []int {
	if n <= 0 {
		return []int{}
	}
	var factors []int
	for i := 1; i*i <= n; i++ {
		if n%i == 0 {
			factors = append(factors, i)
			if i != n/i {
				factors = append(factors, n/i)
			}
		}
	}
	return factors
}

// PrimeFactors returns the prime factorization of n.
func PrimeFactors(n int) map[int]int {
	factors := make(map[int]int)
	if n <= 1 {
		return factors
	}
	for n%2 == 0 {
		factors[2]++
		n /= 2
	}
	for i := 3; i*i <= n; i += 2 {
		for n%i == 0 {
			factors[i]++
			n /= i
		}
	}
	if n > 1 {
		factors[n]++
	}
	return factors
}

// Factorial returns n! for non-negative n.
func Factorial(n int) int {
	if n < 0 {
		panic("Factorial: negative input")
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

// Permutations returns n! / (n-r)!
func Permutations(n, r int) int {
	if r > n || r < 0 || n < 0 {
		return 0
	}
	result := 1
	for i := 0; i < r; i++ {
		result *= (n - i)
	}
	return result
}

// Combinations returns n! / (r! * (n-r)!)
func Combinations(n, r int) int {
	if r > n || r < 0 || n < 0 {
		return 0
	}
	if r > n-r {
		r = n - r
	}
	result := 1
	for i := 0; i < r; i++ {
		result = result * (n - i) / (i + 1)
	}
	return result
}

// SumRange returns the sum of integers from 1 to n.
func SumRange(n int) int {
	if n < 0 {
		return 0
	}
	return n * (n + 1) / 2
}

// SumRangeFromTo returns the sum of integers from a to b (inclusive).
func SumRangeFromTo(a, b int) int {
	if a > b {
		a, b = b, a
	}
	return (b - a + 1) * (a + b) / 2
}
