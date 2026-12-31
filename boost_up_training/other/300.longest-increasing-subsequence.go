/*
 * @lc app=leetcode id=300 lang=golang
 *
 * [300] Longest Increasing Subsequence
 */

// @lc code=start
func lengthOfLIS(nums []int) int {
	n := len(nums)
	if n == 0 || n == 1 {
		return n
	}

	best := 1

	lis := 1
	stack := []int{}
	stack = append(stack, nums[0])

	for i := 1; i < n; i++ {
		x := nums[i]

		if x > stack[len(stack)-1] {
			// able to concat as subseq
			stack = append(stack, x)
			lis += 1 // addd lis length

			best = max(best, lis)

			continue
		}

		if x == stack[len(stack)-1] {
			continue
		}

		// pop element until match x > stack[len(stack)-1] or empty
		for len(stack) > 0 && x < stack[len(stack)-1] {
			stack = stack[:len(stack)-1]
			lis -= 1
		}

		stack = append(stack, x)
		lis += 1 // addd lis length
		best = max(best, lis)
	}

	return best
}

// @lc code=end

