package main

import "strconv"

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

	memo := make([][]int, n)
	for i := 0; i < len(memo); i++ {
		memo[i] = make([]int, k+2)
	}

	var dfs func(thisCity int, stop int) int
	dfs = func(thisCity int, stop int) int {
		if stop > k {
			return -1
		}

		if thisCity == dst {
			// we arrived.
			return 0
		}

		// check memo cache
		cachedCost := memo[thisCity][stop+1]
		if cachedCost > 0 {
			return cachedCost
		}

		cities := citiesMap[thisCity]
		minCost := 999999999

		for _, nextCity := range cities {

			costKey := findCostKey(thisCity, nextCity)
			cost := costMap[costKey]

			x := dfs(nextCity, stop+1)

			if x == -1 {
				continue
			} else {
				minCost = min(minCost, x+cost)
			}
		}

		if minCost == 999999999 {
			return -1
		}

		memo[thisCity][stop+1] = minCost

		return minCost

	}

	return dfs(src, -1)
}

func findCostKey(src, dst int) string {
	return strconv.Itoa(src) + "-" + strconv.Itoa(dst)
}
