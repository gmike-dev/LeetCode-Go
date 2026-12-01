package v1

import "sort"

func nthUglyNumber(n, a, b, c int) int {
	ab, bc, ac := lcm(a, b), lcm(b, c), lcm(a, c)
	abc := lcm(a, bc)
	return sort.Search(2*int(1e9)+1, func(m int) bool {
		return m/a+m/b+m/c-m/ab-m/bc-m/ac+m/abc >= n
	})
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b int) int {
	return a * b / gcd(a, b)
}
