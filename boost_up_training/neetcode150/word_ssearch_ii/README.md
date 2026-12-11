# 212. Word Search II

<br>

---

<br>

## Desc

Given an `m x n` board of characters and a list of strings words, return all words on the board.

Each word must be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once in a word.



## Coding

```go
func findWords(board [][]byte, words []string) []string {
	m, n := len(board), len(board[0])

	used := make(map[string]bool)

	capMap := make(map[byte][]string)
	for _, word := range words {
		cap := word[0]
		capMap[cap] = append(capMap[cap], word)
	}

	visited := make([][]bool, m)
	for i := 0; i < m; i++ {
		visited[i] = make([]bool, n)
	}

	directs := [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	// define dfs ------------------------------------------------
	var dfs func(row, col int, idx int, word string) bool
	dfs = func(row, col int, idx int, word string) bool {
		if idx == len(word) {
			return true
		}

		if row < 0 || row >= m || col < 0 || col >= n ||
			visited[row][col] ||
			board[row][col] != word[idx] {
			return false
		}

		// mark as visited
		visited[row][col] = true
		// explore more
		for _, dir := range directs {
			res := dfs(row+dir[0], col+dir[1], idx+1, word)
			if res {
				visited[row][col] = false // rollback
				return true
			}
		}

		visited[row][col] = false // rollback
		return false
	}

	result := []string{}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {

			capChar := board[i][j]
			for _, word := range capMap[capChar] {
				if used[word] {
					continue
				}
				res := dfs(i, j, 0, word)
				if res {
					used[word] = true
					result = append(result, word)
					// remove from capMap

				}
			}

		}
	}

	return result
}
```

* Time Limit Exceeded 63/65 cases passed (N/A)

<br>

## Refine

```go
func findWords(board [][]byte, words []string) []string {
	root := &Node{}
	for _, word := range words {
		root.add(0, word)
	}

	m, n := len(board), len(board[0])
	visited := make([][]bool, m)
	for i := 0; i < m; i++ {
		visited[i] = make([]bool, n)
	}

	directs := [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	result := []string{}

	// ------------------------------------------------------------------------>
	// define DFS
	var dfs func(row, col int, parent *Node)
	dfs = func(row, col int, parent *Node) {
		if row < 0 || row >= m || col < 0 || col >= n || visited[row][col] {
			return
		}

		ci := board[row][col] - 'a'
		next := parent.branch[ci]
		if next == nil {
			return // no word going this way
		}

		if next.word != "" {
			result = append(result, next.word)
			next.word = "" // clear the node
		}

		visited[row][col] = true
		for _, dir := range directs {
			dfs(row+dir[0], col+dir[1], next)
		}
		visited[row][col] = false

		// prune the tree
		if next.word == "" && isLeaf(next) {
			parent.branch[ci] = nil
		}
	}

	// <------------------------------------------------------------------------

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			dfs(i, j, root)
		}
	}

	return result
}

func isLeaf(n *Node) bool {
	for _, x := range n.branch {
		if x != nil {
			return false
		}
	}

	return true
}

type Node struct {
	word   string
	branch [26]*Node
}

func (n *Node) add(idx int, word string) {
	if idx >= len(word) {
		n.word = word
		return
	}

	ci := word[idx] - 'a'
	if n.branch[ci] == nil {
		n.branch[ci] = &Node{}
	}

	n.branch[ci].add(idx+1, word)
}
```

<br>


* 65/65 cases passed (26 ms)
* Your runtime beats 88.71 % of golang submissions
* Your memory usage beats 55.64 % of golang submissions (8.7 MB)

<br>

## Time & Space Complexity

```
m × n = board size
W = number of words
L = length of the longest word

Build the trie	O(W·L)	Each letter of each word is one step in add
Search the board	O(m·n · 4·3^(L−1))	Below
```