package n1201_ugly_number_iii

func nthUglyNumber(n int, a int, b int, c int) int {
	ab, bc, ac := lcm(a, b), lcm(b, c), lcm(a, c)
	abc := lcm(a, bc)
	l := 0
	r := 2 * int(1e9)
	for l < r {
		m := l + (r-l)/2
		cnt := m/a + m/b + m/c - m/ab - m/bc - m/ac + m/abc
		if cnt < n {
			l = m + 1
		} else {
			r = m
		}
	}
	return r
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
