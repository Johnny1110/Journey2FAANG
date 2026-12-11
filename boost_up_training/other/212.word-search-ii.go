/*
 * @lc app=leetcode id=212 lang=golang
 *
 * [212] Word Search II
 */

// @lc code=start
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

// @lc code=end

