# 215. Kth Largest Element in an Array

<br>

---

<br>

## Coding

```go
func findKthLargest(nums []int, k int) int {
	h := make(MinHeap, 0, k)
	heap.Init(&h)

	for _, num := range nums {
		heap.Push(&h, num)

		if h.Len() > k {
			heap.Pop(&h)
		}
	}

	return h[0]

}

// heap.Interface = sort.Interface + Push/Pop
// type Interface interface {
// 	Len() int
// 	Less(i, j int) bool
// 	Swap(i, j int)
// 	Push(x any) // add x as element Len()
// 	Pop() any   // remove and return element Len()-1
// }

type MinHeap []int

func (s MinHeap) Len() int {
	return len(s)
}

func (s MinHeap) Less(i, j int) bool {
	return s[i] < s[j]
}

func (s MinHeap) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	val := old[n-1]
	*h = old[:n-1]
	return val
}
```

<br>
<br>

## Time & Space Complexity

```
Assume: N = len of nums

Time: O(N * log k)
Space: O(k)
```