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

```go

```

<br>
<br>

## Time & Space Complexity

```
Assume:

Time:
Space:
```