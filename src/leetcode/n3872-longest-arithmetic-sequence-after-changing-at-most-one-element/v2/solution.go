package v2

func longestArithmetic(nums []int) int {
	n := len(nums)
	right := make([]int, n)
	right[n-1] = 1
	right[n-2] = 2
	prevDiff := nums[n-1] - nums[n-2]
	for i := n - 3; i >= 0; i-- {
		diff := nums[i+1] - nums[i]
		if diff == prevDiff {
			right[i] = right[i+1] + 1
		} else {
			right[i] = 2
		}
		prevDiff = diff
	}
	left := 1
	leftDiff := 0
	res := 1 + right[1]
	for i := 1; i < n-1; i++ {
		res = max(res, left+1, 1+right[i+1])
		span := nums[i+1] - nums[i-1]
		rightDiff := 0
		if i < n-2 {
			rightDiff = nums[i+2] - nums[i+1]
		}
		if 2*leftDiff == span {
			if rightDiff == leftDiff {
				res = max(res, left+1+right[i+1])
			} else {
				res = max(res, left+2)
			}
		} else if 2*rightDiff == span {
			res = max(res, right[i+1]+2)
		}
		d := nums[i] - nums[i-1]
		if leftDiff == d {
			left++
		} else {
			left = 2
		}
		leftDiff = d
	}
	res = max(res, left+1)
	return res
}
