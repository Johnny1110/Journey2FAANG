/*
 * @lc app=leetcode id=287 lang=golang
 *
 * [287] Find the Duplicate Number
 */

// @lc code=start
func findDuplicate(nums []int) int {

	jump := func(nums []int, idx, step int) int {
		if step == 1 {
			return nums[idx]
		} else if step == 2 {
			return nums[nums[idx]]
		}
		panic("")
	}

	// phase 1: find meeting point
	fast, slow := 0, 0
	for {
		fast = jump(nums, fast, 2)
		slow = jump(nums, slow, 1)

		if fast == slow {
			break
		}
	}

	// phase 2: find entrance point
	fast = 0 // reset one point
	for {
		fast = jump(nums, fast, 1)
		slow = jump(nums, slow, 1)

		if fast == slow {
			break
		}
	}

	return slow
}

// @lc code=end

