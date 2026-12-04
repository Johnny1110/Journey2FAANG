# 208. Implement Trie (Prefix Tree)

<br>

---

<br>

## Coding

```go
type Trie struct {
	root *Node
}

func Constructor() Trie {
	return Trie{
		root: NewNode(),
	}
}

func (this *Trie) Insert(word string) {
	root := this.root
	if word == "" {
		root.end = true
	}

	root.insert(0, word)
}

func (this *Trie) Search(word string) bool {
	root := this.root
	if word == "" {
		return root.end
	}

	return root.search(0, word)

}

func (this *Trie) StartsWith(prefix string) bool {
	root := this.root
	if prefix == "" {
		return true
	}

	return root.startsWith(0, prefix)
}

// ------------------------------------------
type Node struct {
	end    bool
	branch [26]*Node
}

func NewNode() *Node {
	return &Node{}
}

func (n *Node) insert(idx int, word string) {
	if idx >= len(word) {
		n.end = true
		return
	}

	char := charVal(word[idx])
	targetNode := n.branch[char]
	if targetNode == nil {
		targetNode = NewNode()
		n.branch[char] = targetNode
	}

	targetNode.insert(idx+1, word)

}

func (n *Node) search(idx int, word string) bool {
	if idx == len(word) {
		return n.end
	}

	char := charVal(word[idx])
	targetNode := n.branch[char]
	if targetNode == nil {
		return false
	}

	return targetNode.search(idx+1, word)
}

func (n *Node) startsWith(idx int, word string) bool {
	if idx == len(word) {
		return true
	}

	char := charVal(word[idx])
	targetNode := n.branch[char]
	if targetNode == nil {
		return false
	}

	return targetNode.startsWith(idx+1, word)
}

func charVal(char byte) int {
	return int(char) - 'a'
}
```

* 17/17 cases passed (34 ms)
* Your runtime beats 69.17 % of golang submissions
* Your memory usage beats 49.03 % of golang submissions (16.2 MB)

<br>
<br>

## Time & Space Complexity

```
Assume: N = word length

Time: O(N)
Space: O(N)
```