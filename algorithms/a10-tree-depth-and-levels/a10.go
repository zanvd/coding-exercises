// Package a10 is A10 — Tree depth & levels.
//
// TreeNode and BuildTree are given and complete. Implement MaxDepth and LevelOrder.
package a10

// TreeNode is a binary tree node.
type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// BuildTree builds a tree from a level-order list, where nil marks a missing child. Every
// other element must be an int.
func BuildTree(values []any) *TreeNode {
	if len(values) == 0 || values[0] == nil {
		return nil
	}
	root := &TreeNode{Val: values[0].(int)}
	queue := []*TreeNode{root}
	for i := 1; len(queue) > 0 && i < len(values); {
		node := queue[0]
		queue = queue[1:]
		if i < len(values) && values[i] != nil {
			node.Left = &TreeNode{Val: values[i].(int)}
			queue = append(queue, node.Left)
		}
		i++
		if i < len(values) && values[i] != nil {
			node.Right = &TreeNode{Val: values[i].(int)}
			queue = append(queue, node.Right)
		}
		i++
	}
	return root
}

// ---- your code ----

// MaxDepth returns the number of nodes on the longest root-to-leaf path.
func MaxDepth(root *TreeNode) int {
	panic("implement MaxDepth")
}

// LevelOrder returns node values grouped by depth, left to right.
func LevelOrder(root *TreeNode) [][]int {
	panic("implement LevelOrder")
}
