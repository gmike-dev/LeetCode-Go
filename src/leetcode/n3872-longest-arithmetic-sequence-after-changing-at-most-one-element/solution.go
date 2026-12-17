package n3872_longest_arithmetic_sequence_after_changing_at_most_one_element

func longestArithmetic(nums []int) int {
	n := len(nums)
	left := make([]int, n)
	leftD := make([]int, n)
	right := make([]int, n)
	rightD := make([]int, n)
	left[0] = 1
	left[1] = 2
	leftD[1] = nums[1] - nums[0]
	for i := 2; i < n; i++ {
		leftD[i] = nums[i] - nums[i-1]
		if leftD[i-1] == leftD[i] {
			left[i] = left[i-1] + 1
		} else {
			left[i] = 2
		}
	}
	right[n-1] = 1
	right[n-2] = 2
	rightD[n-2] = nums[n-1] - nums[n-2]
	for i := n - 3; i >= 0; i-- {
		rightD[i] = nums[i+1] - nums[i]
		if rightD[i] == rightD[i+1] {
			right[i] = right[i+1] + 1
		} else {
			right[i] = 2
		}
	}
	res := max(1+right[1], left[n-2]+1)
	for i := 1; i < n-1; i++ {
		res = max(res, left[i-1]+1, 1+right[i+1])
		d := nums[i+1] - nums[i-1]
		if d%2 == 0 {
			d /= 2
			if leftD[i-1] == d && rightD[i+1] == d {
				res = max(res, left[i-1]+1+right[i+1])
			} else if leftD[i-1] == d {
				res = max(res, left[i-1]+2)
			} else if rightD[i+1] == d {
				res = max(res, right[i+1]+2)
			}
		}
	}
	return res
}
