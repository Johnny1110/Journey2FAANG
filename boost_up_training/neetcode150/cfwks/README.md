# 787. Cheapest Flights Within K Stops

<br>

---

<br>

## Desc

There are `n` cities connected by some number of flights. You are given an array flights where flights[i] = [fromi, toi, pricei] indicates that there is a flight from city fromi to city toi with cost pricei.

You are also given three integers `src`, `dst`, and `k`, return the cheapest price from src to dst with at most `k` stops. If there is no such route, return -1.

<br>

```
Input: n = 4, flights = [[0,1,100],[1,2,100],[2,0,100],[1,3,600],[2,3,200]], src = 0, dst = 3, k = 1
Output: 700

Explanation:
The optimal path with at most 1 stop from city 0 to 3 is marked in red and has cost 100 + 600 = 700.
Note that the path through cities [0,1,2,3] is cheaper but is invalid because it uses 2 stops.
```


<br>
<br>

## Coding

```go
func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	// create map
	citiesMap := make(map[int][]int)
	costMap := make(map[string]int)

	for _, f := range flights {
		from, to, cost := f[0], f[1], f[2]
		costKey := findCostKey(from, to)
		citiesMap[from] = append(citiesMap[from], to)
		costMap[costKey] = cost
	}

	var dfs func(thisCity int, stop int, visited map[int]bool) int
	dfs = func(thisCity int, stop int, visited map[int]bool) int {
		if stop > k {
			return -1
		}

		if thisCity == dst {
			// we arrived.
			return 0
		}

		visited[thisCity] = true

		cities := citiesMap[thisCity]
		minCost := 999999999

		for _, nextCity := range cities {
			if visited[nextCity] {
				continue
			}

			costKey := findCostKey(thisCity, nextCity)
			cost := costMap[costKey]

			x := dfs(nextCity, stop+1, visited)

			if x == -1 {
				continue
			} else {
				minCost = min(minCost, x+cost)
			}
		}

		visited[thisCity] = false

		if minCost == 999999999 {
			return -1
		}

		return minCost

	}

	return dfs(src, -1, make(map[int]bool))
}

func findCostKey(src, dst int) string {
	return strconv.Itoa(src) + "-" + strconv.Itoa(dst)
}
```

Time Limit Exceeded
* 30/59 cases passed (N/A)

<br>

## Coding - Refine (Bellman-Ford Algo)

* 最多 k 個停靠站 = 最多走 k+1 條邊。每一輪最多多走一條邊，所以迴圈跑 k+1 次。

```go
var INF = 9999999999

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	bellman := make([]int, n)
	for city := range n {
		bellman[city] = INF
	}

	bellman[src] = 0 // init src

	for round := 0; round <= k; round++ {

		tmp := slices.Clone(bellman)
		// why clone?: 如果原地更新，同一輪內可能讀到剛更新的值，等於一輪搭了兩班以上，超過 k 站的限制。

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
```

<br>
<br>

## Time & Space Complexity

```
Assume: n = cities count, X = len(flights)

Time: O( (k+1) * (n + X) ) -> bellman slices clone is O(n)
Space: O(n)
```

### 後遇到類似題目時判斷：

* 有限制邊數 → 要 clone（每輪只能多走一條邊）
* 沒限制邊數 → 原地更新即可（標準 Bellman-Ford，跑 V-1 輪）V-1 代表每個城市都走一次的路線最多幾條邊