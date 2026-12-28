# 287. Find the Duplicate Number (Floyd 2 Phase)

<br>

---

<br>


## Desc

Given an array of integers nums containing `n + 1` integers where each integer is in the range `[1, n]` inclusive.

There is only one repeated number in nums, return this repeated number.

You must solve the problem without modifying the array nums and using only constant extra space.


<br> 

Example 1:

```
Input: nums = [1,3,4,2,2]
Output: 2
```

Example 2:

```
Input: nums = [3,1,3,4,2]
Output: 3
```

Example 3:
```
Input: nums = [3,3,3,3,3]
Output: 3
```

<br>
<br>

## Coding

```go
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
```

<br>
<br>

## Time & Space Complexity

```
Assume: N = len(nums)

Time: O(N)
Space: O(1)
```