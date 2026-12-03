# 207. Course Schedule

<br>

---

<br>

## Coding - BFS, topological sort (Kahn's algorithm)

```go
func canFinish(numCourses int, prerequisites [][]int) bool {
	// indegree -> node's indegree count.
	indegree := make([]int, numCourses)
	// graph, [][]int -> graph[a] means the courses nedd course-a as prerequissites
	graph := make([][]int, numCourses)

	// fill the data structures
	for _, pr := range prerequisites {
		a, b := pr[0], pr[1]
		indegree[a]++ // add indegree
		graph[b] = append(graph[b], a)
	}

	// TOOD ...
	q := Queue([]int{})
	for i, cnt := range indegree {
		if cnt == 0 {
			q.Push(i)
		}
	}

	for q.Len() > 0 {
		course := q.Pop()
		numCourses--
		if numCourses == 0 {
			return true
		}

		directs := graph[course]
		for _, c := range directs {
			indegree[c]--
			if indegree[c] == 0 {
				q.Push(c)
			}
		}
	}

	return false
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

55/55 cases passed (2 ms)
Your runtime beats 58.45 % of golang submissions
Your memory usage beats 17.31 % of golang submissions (8.7 MB)

<br>
<br>

## Time & Space Complexity

```
Assume: V = numCourses and E = len(prerequisites)

Time: O(V + E)
Space: O(V + E)
```

<br>
<br>

## Coding - DFS

```go
func canFinish(numCourses int, prerequisites [][]int) bool {
	state := make([]State, numCourses)

	// graph
	graph := make([][]int, numCourses)

	// init graph and indegree
	for _, pre := range prerequisites {
		c1, c2 := pre[0], pre[1]
		graph[c2] = append(graph[c2], c1)
	}

	var dfs func(course int) bool
	dfs = func(course int) bool {
		if state[course] == VISITING {
			return false // cycle
		} else if state[course] == DONE {
			return true // cleared
		}

		// mark curr course VISITING
		state[course] = VISITING

		// explore
		for _, next := range graph[course] {
			if !dfs(next) {
				return false
			}
		}

		state[course] = DONE
		return true
	}

	for i := 0; i < numCourses; i++ {
		if !dfs(i) {
			return false
		}
	}

	return true
}

type State int

const (
	NONE State = iota
	VISITING
	DONE
)
```

* 55/55 cases passed (2 ms)
* Your runtime beats 57.36 % of golang submissions
* Your memory usage beats 10.38 % of golang submissions (9 MB)

<br>
<br>

## Time & Space Complexity

```
Assume: V = numCourses and E = len(prerequisites)

Time: O(V + E)
Space: O(V + E)
```