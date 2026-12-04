/*
 * @lc app=leetcode id=208 lang=golang
 *
 * [208] Implement Trie (Prefix Tree)
 */

// @lc code=start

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
		return root.end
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

/**
 * Your Trie object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Insert(word);
 * param_2 := obj.Search(word);
 * param_3 := obj.StartsWith(prefix);
 */
// @lc code=end

