# 778. Swim in Rising Water

<br>

---

<br>

## Example

```
Input: grid = [
                [0,2],
                [1,3]
              ]
Output: 3

Explanation:
At time 0, you are in grid location (0, 0).
You cannot go anywhere else because 4-directionally adjacent neighbors have a higher elevation than t = 0.
You cannot reach point (1, 1) until time 3.
When the depth of water is 3, we can swim anywhere inside the grid.
```

<br>
<br>

## Coding

```go
func swimInWater(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	minT := max(grid[0][0], grid[m-1][n-1])
	maxT := findMax(grid)

	directs := [][]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
	}

	var dfs func(row, col, t int, state [][]bool)

	dfs = func(row, col, t int, state [][]bool) {
		if row < 0 || row >= m || col < 0 || col >= n || state[row][col] {
			return
		}

    // O(1)
		evel := grid[row][col]
		if evel <= t {
			state[row][col] = true

			// explore 4 dirs
			for _, dir := range directs {
				dfs(row+dir[0], col+dir[1], t, state)
			}
		}
	}

	// main: iterate t (couldd using bin search to refine)
  
	for t := minT; t <= maxT; t++ {
		state := make([][]bool, m)
		for i := 0; i < m; i++ {
			state[i] = make([]bool, n)
		}

		dfs(0, 0, t, state)

		if state[m-1][n-1] {
			return t
		}
	}

	return -1
}

func findMax(grid [][]int) int {
	val := grid[0][0]
	for _, a := range grid {
		for _, b := range a {
			val = max(val, b)
		}
	}

	return val
}
```

* 43/43 cases passed (8 ms)
* Your runtime beats 30 % of golang submissions
* Your memory usage beats 5.71 % of golang submissions (11.2 MB)

<br>
<br>

## Time & Space Complexity


```
Assume: m, n, t

Time: O(m*n⁴)
Space: O(m * n) max call stack could be like this.
```

<br>
<br>

## Coding - Binary Search Refine

```go
func swimInWater(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	minT := max(grid[0][0], grid[m-1][n-1])
	maxT := findMax(grid)

	directs := [][]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
	}

	var dfs func(row, col, t int, state [][]bool)

	dfs = func(row, col, t int, state [][]bool) {
		if row < 0 || row >= m || col < 0 || col >= n || state[row][col] {
			return
		}

		evel := grid[row][col]
		if evel <= t {
			state[row][col] = true

			// explore 4 dirs
			for _, dir := range directs {
				dfs(row+dir[0], col+dir[1], t, state)
			}
		}
	}

	// main: iterate t (couldd using bin search to refine)
	for minT < maxT {
		t := (maxT + minT) / 2
		state := make([][]bool, m)
		for i := 0; i < m; i++ {
			state[i] = make([]bool, n)
		}

		dfs(0, 0, t, state)

		if state[m-1][n-1] {
			// better t in the left side
			maxT = t
		} else {
			// better T in the right
			minT = t + 1
		}
	}

	return minT
}

func findMax(grid [][]int) int {
	val := grid[0][0]
	for _, a := range grid {
		for _, b := range a {
			val = max(val, b)
		}
	}

	return val
}
```

## Time & Space Complexity


```
Assume: n = len(grid)

Time: Time: O(n² log n)
Space: O(n²)
```