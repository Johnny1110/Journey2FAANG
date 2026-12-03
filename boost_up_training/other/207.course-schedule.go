/*
 * @lc app=leetcode id=207 lang=golang
 *
 * [207] Course Schedule
 */
// @lc code=start
// Input: numCourses = 2, prerequisites = [[1,0]]
// Output: true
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

// @lc code=end

