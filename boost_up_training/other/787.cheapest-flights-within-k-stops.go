/*
 * @lc app=leetcode id=787 lang=golang
 *
 * [787] Cheapest Flights Within K Stops
 */

// @lc code=start
var INF = 9999999999

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	bellman := make([]int, n)
	for city := range n {
		bellman[city] = INF
	}

	bellman[src] = 0 // init src

	for round := 0; round <= k; round++ {

		tmp := slices.Clone(bellman)
		// why clone?: 在同一個 round 中，航班之間會互相影響，每一個航班的運算必須用原本乾淨的 bellman
		// 運算過後的 min cost 鮮血入到 tmp 中保存，round 結束之後回寫到 bellman 中．

		for _, f := range flights {
			from, to, cost := f[0], f[1], f[2]
			if bellman[from] == INF {
				continue // can not relax `to``, bcuz `from`` is not unlock yet.
			}

			tmp[to] = min(tmp[to], bellman[from]+cost)
		}

		bellman = tmp
	}

	if bellman[dst] == INF {
		return -1
	} else {
		return bellman[dst]
	}
}

// @lc code=end

