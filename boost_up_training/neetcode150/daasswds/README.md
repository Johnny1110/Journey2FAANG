# 211. Design Add and Search Words Data Structure

<br>

---

<br>

## Coding

```go
type WordDictionary struct {
	root *Node
}

func Constructor() WordDictionary {
	return WordDictionary{
		root: &Node{},
	}
}

func (this *WordDictionary) AddWord(word string) {
	this.root.add(0, word)
}

func (this *WordDictionary) Search(word string) bool {
	return this.root.search(0, word)
}

// ------------------------------
type Node struct {
	end    bool
	branch [26]*Node
}

func (n *Node) add(idx int, word string) {
	if idx == len(word) {
		n.end = true
		return
	}

	ci := charToIdx(word[idx])
	target := n.branch[ci]
	if target == nil {
		target = &Node{}
		n.branch[ci] = target
	}
	target.add(idx+1, word)
}

func (n *Node) search(idx int, word string) bool {
	if idx == len(word) {
		return n.end
	}

	x := word[idx]

	if x == '.' {
		// explore all exists branch
		for _, b := range n.branch {
			if b != nil {
				res := b.search(idx+1, word)
				if res {
					return true
				}
			}
		}

		return false
	}

	ci := charToIdx(x)
	target := n.branch[ci]
	if target == nil {
		return false
	}

	return target.search(idx+1, word)
}

func charToIdx(char byte) int {
	return int(char) - 'a'
}
```

31/31 cases passed (555 ms)
Your runtime beats 27.45 % of golang submissions
Your memory usage beats 25.49 % of golang submissions (71.7 MB)

<br>
<br>

# Time & Space Complexity

```
Assume: N = len of word

Time: Add() -> O(N), Search() -> O(N), worse case O(26^N)
Space: O(N)
```