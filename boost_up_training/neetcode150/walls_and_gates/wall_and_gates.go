package wallandgartes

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
