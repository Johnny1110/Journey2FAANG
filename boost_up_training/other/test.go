package main

func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}

	// having house - 1 case ==============
	a, b := nums[0], max(nums[0], nums[1])

	for i := 2; i < len(nums)-1; i++ {
		val := max(nums[i]+a, b)
		a = b
		b = val
	}
	tempBest := b
	// having last house case ==============
	a, b = nums[1], max(nums[1], nums[2])
	for i := 3; i < len(nums); i++ {
		val := max(nums[i]+a, b)
		a = b
		b = val
	}

	return max(tempBest, b)
}
