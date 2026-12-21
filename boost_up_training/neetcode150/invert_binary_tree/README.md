# 226. Invert Binary Tree

<br>

---

<br>

## Coding

```go
func invertTree(root *TreeNode) *TreeNode {

	var swapSub func(node *TreeNode)
	swapSub = func(node *TreeNode) {
		if node == nil {
			return
		}
		node.Left, node.Right = node.Right, node.Left
		swapSub(node.Left)
		swapSub(node.Right)
	}

	swapSub(root)

	return root
}
```

<br>
<br>

## Time & Space Complexity

```
Assume: N = node count, K = layer of tree

Time: O(N)
Space: O(K)
```