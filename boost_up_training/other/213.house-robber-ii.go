/*
 * @lc app=leetcode id=213 lang=golang
 *
 * [213] House Robber II
 */

// @lc code=start
func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	} else if len(nums) == 2 {
		return max(nums[0], nums[1])
	}

	a, b := robLine(nums[1:]), robLine(nums[:len(nums)-1])

	return max(a, b)
}

func robLine(nums []int) int {
	a, b := 0, 0

	for i := 0; i < len(nums); i++ {
		val := max(a+nums[i], b)
		a, b = b, val
	}

	return b
}

// @lc code=end

