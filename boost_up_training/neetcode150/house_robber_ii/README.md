# 213. House Robber II

<br>

---

<br>

## Coding

```go
func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	} else if len(nums) == 2 {
		return max(nums[0], nums[1])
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
```

* 75/75 cases passed (0 ms)
* Your runtime beats 100 % of golang submissions
* Your memory usage beats 44.86 % of golang submissions (4.7 MB)

## Time & Space Complexity

```
Assume: N = len of nums

Time: O(2*N)
Space: O(1)
```

<br>
<br>

## Coding - Refine

```go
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
```