# 217. Contains Duplicate

<br>

---

<br>

## Coding

```go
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
```

<br>
<br>

## Time & Space Complexity

```
Assume: N = len of nums

Time: O(N)
Space: O(N)
```