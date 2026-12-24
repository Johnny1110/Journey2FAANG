# 286. Walls and Gates

<br>

---

<br>

You get an `m × n` grid of rooms. Each cell holds one of three values:

* -1: a wall or obstacle.
* 0: a gate.
* INF (2147483647): an empty room.

Fill each empty room, in place, with its distance to the nearest gate. You move up, down, left and right, one step per move, and you can't pass through walls. If a room can't reach any gate, leave it as INF. Return nothing.

<br>

example:

```
Input:
 ∞  -1   0   ∞
 ∞   ∞   ∞  -1
 ∞  -1   ∞  -1
 0  -1   ∞   ∞

Output:
 3  -1   0   1
 2   2   1  -1
 1  -1   2  -1
 0  -1   3   4
```

* Constraints: `1 ≤ m, n ≤ 250`, and each cell is `-1`, `0` or `2147483647`.

## Coding

```go
const INF = 2147483647

func wallsAndGates(rooms [][]int) {
	if len(rooms) == 0 {
		return
	}

	m, n := len(rooms), len(rooms[0])
	if n == 0 {
		return
	}

	directs := [][]int{
		{1, 0}, {0, 1}, {-1, 0}, {0, -1},
	}

	queue := Queue([][]int{})

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if rooms[i][j] == 0 {
				queue.Push([]int{i, j})
			}
		}
	}

	level := 0
	for queue.Len() > 0 {
		level++
		currLevelLen := queue.Len()
		for i := 0; i < currLevelLen; i++ {
			node := queue.Pop()

			for _, dir := range directs {
				row, col := node[0]+dir[0], node[1]+dir[1]

				if row < 0 || row >= m || col < 0 || col >= n || rooms[row][col] != INF {
					continue
				}

				rooms[row][col] = level
				queue.Push([]int{row, col})
			}
		}
	}
}

type Queue [][]int

func (q Queue) Len() int {
	return len(q)
}

func (q *Queue) Push(node []int) {
	*q = append(*q, node)
}

func (q *Queue) Pop() []int {
	old := *q
	val := old[0]
	*q = old[1:]
	return val
}

```

<br>
<br>

## Time & Space Complexity

```
Assume: m , n

Time: O(m*n)
Space: O(m*n)
```