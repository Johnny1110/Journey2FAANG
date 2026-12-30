# 295. Find Median from Data Stream

<br>

---

<br>

## Coding


```go
type MedianFinder struct {
	maxHeap *IntHeap
	minHeap *IntHeap
	len     int
}

func Constructor() MedianFinder {
	return MedianFinder{
		maxHeap: NewIntHeap(false),
		minHeap: NewIntHeap(true),
		len:     0,
	}

}

func (this *MedianFinder) AddNum(num int) {
	this.len += 1
	heap.Push(this.maxHeap, num)

	if this.maxHeap.Len() > this.minHeap.Len() {
		// move max val in maxHeap to the min side
		val := heap.Pop(this.maxHeap)
		heap.Push(this.minHeap, val)
	}

	// check if need swap
	if this.maxHeap.Len() > 0 && this.minHeap.Len() > 0 && this.maxHeap.Peek().(int) > this.minHeap.Peek().(int) {
		// swap
		a, b := heap.Pop(this.maxHeap), heap.Pop(this.minHeap)
		heap.Push(this.maxHeap, b)
		heap.Push(this.minHeap, a)
	}

	//fmt.Printf("addNUm(%v), maxHeap:%v, minHeap:%v \n", num, this.maxHeap, this.minHeap)
}

func (this *MedianFinder) FindMedian() float64 {
	median := 0.0
	if this.len%2 == 0 {
		// even
		a, b := this.maxHeap.Peek(), this.minHeap.Peek()
		median = float64(a.(int)+b.(int)) / 2
	} else {
		// odd
		x := this.minHeap.Peek().(int)
		median = float64(x)
	}

	return median
}

// impl Heap
type IntHeap struct {
	isMin bool
	body  []int
}

func NewIntHeap(isMin bool) *IntHeap {
	return &IntHeap{
		isMin: isMin,
		body:  []int{},
	}
}

func (h IntHeap) Len() int {
	return len(h.body)
}

func (h IntHeap) Swap(i, j int) {
	h.body[i], h.body[j] = h.body[j], h.body[i]
}

func (h IntHeap) Less(i, j int) bool {
	if h.isMin {
		// minHeap
		return h.body[i] < h.body[j]
	} else {
		return h.body[i] > h.body[j]
	}
}

func (h *IntHeap) Push(val any) {
	h.body = append(h.body, val.(int))
}

func (h *IntHeap) Pop() any {
	n := len(h.body)
	val := h.body[n-1]
	h.body = h.body[:n-1]
	return val
}

func (h IntHeap) Peek() any {
	return h.body[0]
}
```

<br>
<br>

## Time & Space Complexity

```
Assume: N = number of nums

Time: Add() -> O(log N), FindMedian -> O(1)
Space: O(N)
```