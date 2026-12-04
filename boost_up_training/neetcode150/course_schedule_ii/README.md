# 210. Course Schedule II

<br>

---

<br>

## Coding

```go
func findOrder(numCourses int, prerequisites [][]int) []int {
	result := []int{}

	queue := Queue([]int{})
	indegree := make([]int, numCourses)
	graph := make([][]int, numCourses)

	for _, pre := range prerequisites {
		c1, c2 := pre[0], pre[1]
		indegree[c1]++ // add inddegree
		graph[c2] = append(graph[c2], c1)
	}

	for course := range numCourses {
		if indegree[course] == 0 {
			queue.Push(course)
		}
	}

	for queue.Len() > 0 {
		course := queue.Pop()
		result = append(result, course)

		for _, next := range graph[course] {
			indegree[next]--
			if indegree[next] == 0 {
				queue.Push(next)
			}
		}
	}

	if len(result) < numCourses {
		return []int{}
	}

	return result
}

type Queue []int

func (q *Queue) Len() int {
	return len(*q)
}

func (q *Queue) Push(val int) {
	*q = append(*q, val)
}

func (q *Queue) Pop() int {
	old := *q
	val := old[0]
	*q = old[1:]
	return val
}
```

<br>
<br>

## Time Space Complexity

```
Assume: K = numCourses, R = len of prerequisites

Time: O(K+R)
Space: O(K+R)
```