package main

import (
	"fmt"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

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

	res := string(root.Val) + "," + ls + "," + rs
	fmt.Printf("s: %v\n", res)
	return res
}

// Deserializes your encoded data to tree.
func (this *Codec) deserialize(data string) *TreeNode {
	nodes := strings.Split(data, ",")

	return this.deseri(nodes)
}

func (this *Codec) deseri(data []string) *TreeNode {
	val := data[this.x]
	if val == "nil" {
		return nil
	}

	this.x += 1

	k, _ := strconv.Atoi(val)
	node := &TreeNode{
		Val:   k,
		Left:  this.deseri(data),
		Right: this.deseri(data),
	}

	return node
}
