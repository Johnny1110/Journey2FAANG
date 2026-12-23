# 286. Walls and Gates

<br>

---

<br>

You get an `m × n` grid of rooms. Each cell holds one of three values:

* -1: a wall or obstacle.
* 0: a gate.
* INF (2147483647): an empty room.

Fill each empty room, in place, with its distance to the nearest gate. You move up, down, left and right, one step per move, and you can't pass through walls. If a room can't reach any gate, leave it as INF. Return nothing.

<br>

example:

```
Input:
 ∞  -1   0   ∞
 ∞   ∞   ∞  -1
 ∞  -1   ∞  -1
 0  -1   ∞   ∞

Output:
 3  -1   0   1
 2   2   1  -1
 1  -1   2  -1
 0  -1   3   4
```

* Constraints: `1 ≤ m, n ≤ 250`, and each cell is `-1`, `0` or `2147483647`.

## Coding

```go
func wallsAndGates(rooms [][]int) {

}
```

<br>
<br>

## Time & Space Complexity

```
Assume:

Time:
Space:
```