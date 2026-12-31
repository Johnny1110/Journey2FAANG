# 297. Serialize and Deserialize Binary Tree 

<br>

---

<br>

## Desc

Example:

```
Input: root = [1,2,3,null,null,4,5]
Output: [1,2,3,null,null,4,5]
```

<br>
<br>

## Coding

```go
type Codec struct {
	x int
}

func Constructor() Codec {
	return Codec{}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	if root == nil {
		return "nil"
	}

	left, right := root.Left, root.Right
	ls := this.serialize(left)
	rs := this.serialize(right)

	res := strconv.Itoa(root.Val) + "," + ls + "," + rs
	return res
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	nodes := strings.Split(data, ",")

	return this.deseri(nodes)
}

func (this *Codec) deseri(data []string) *TreeNode {
	val := data[this.x]

	this.x += 1
	if val == "nil" {
		return nil
	}

	k, _ := strconv.Atoi(val)
	node := &TreeNode{
		Val:   k,
		Left:  this.deseri(data),
		Right: this.deseri(data),
	}

	return node
}
```

<br>

* 53/53 cases passed (13 ms)
* Your runtime beats 24.83 % of golang submissions
* Your memory usage beats 21.48 % of golang submissions (9.8 MB)

<br>
<br>

## Time & Space Complexity

```
Assume: N = length of TreeNode Amount, K = height of Tree

Time: O(N)
Space: O(K) - callstack
```

<br>
<br>

## Coding - Refactor Clean Code

```go
type Codec struct {
	x int
}

func Constructor() Codec {
	return Codec{}
}

// Serializes a tree to a single string.
func (this *Codec) serialize(root *TreeNode) string {
	var sb strings.Builder
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			sb.WriteString("#,")
			return
		}

		sb.WriteString(strconv.Itoa(n.Val))
		sb.WriteString(",")
		dfs(n.Left)
		dfs(n.Right)
	}

	dfs(root)
	return sb.String()
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	tokens := strings.Split(data, ",")
	idx := 0

	var dfs func() *TreeNode
	dfs = func() *TreeNode {
		tok := tokens[idx]
		idx++

		if tok == "#" { // nil
			return nil
		}

		val, _ := strconv.Atoi(tok)
		node := &TreeNode{
			Val: val,
		}

		node.Left = dfs()
		node.Right = dfs()

		return node
	}

	return dfs()
}
```