/*
 * @lc app=leetcode id=217 lang=golang
 *
 * [217] Contains Duplicate
 */

// @lc code=start
func containsDuplicate(nums []int) bool {
	hset := make(map[int]bool)

	for _, num := range nums {
		if hset[num] {
			return true
		}
		hset[num] = true
	}
	return false
}

// @lc code=end

