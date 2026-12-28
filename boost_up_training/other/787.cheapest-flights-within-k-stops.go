/*
 * @lc app=leetcode id=787 lang=golang
 *
 * [787] Cheapest Flights Within K Stops
 */

// @lc code=start
var INF = 9999999999

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	bellman := make(map[int]int)
	for city := range n {
		bellman[city] = INF
	}

	for stop := 0; stop <= k; stop++ {

	}
}

// @lc code=end

