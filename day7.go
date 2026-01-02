package main

import (
	"fmt"
)

type Tree struct {
	nodes []*Node
}

type Node struct {
	position    Position
	parent      *Node
	left, right *Node
}

type Position struct {
	row, col int
}

func day7() {
	grid := createGrid("files/day7/input")
	tree := buildTree(grid)

	memory := make(map[*Node]int)
	paths := countPaths(tree.nodes[0], memory)

	fmt.Println("Total paths:", paths)
	fmt.Printf("Cached nodes: %d\n", len(memory))
}

func countPaths(n *Node, memory map[*Node]int) int {
	if n == nil {
		return 0
	}

	// Check if we've already computed this node
	if count, exists := memory[n]; exists {
		return count
	}

	// Base case: leaf node
	if n.left == nil && n.right == nil {
		return 1
	}

	// Recursive case: compute and cache result
	count := countPaths(n.left, memory) + countPaths(n.right, memory)
	memory[n] = count
	return count
}

func buildTree(grid [][]string) Tree {
	var tree Tree

	for rowIndex, row := range grid {
		for colIndex, column := range row {
			if rowIndex == 0 {
				if column == "S" {
					continue
				}
			}
			if column == "^" {
				node := &Node{position: Position{row: rowIndex, col: colIndex}}

				var parents []*Node
				for _, existingNode := range tree.nodes {
					if existingNode.position.col == colIndex-1 && existingNode.right == nil {
						existingNode.right = node
						parents = append(parents, existingNode)
					}
					if existingNode.position.col == colIndex+1 && existingNode.left == nil {
						existingNode.left = node
						parents = append(parents, existingNode)
					}
				}
				if len(parents) != 0 {
					node.parent = parents[0]
				}

				tree.nodes = append(tree.nodes, node)
			}
		}
		if rowIndex == len(grid)-1 {
			for _, existingNode := range tree.nodes {
				if existingNode.left == nil {
					nodeLeft := &Node{position: Position{row: rowIndex, col: existingNode.position.col - 1}, parent: existingNode}
					existingNode.left = nodeLeft
					tree.nodes = append(tree.nodes, nodeLeft)
				}
				if existingNode.right == nil {
					nodeRight := &Node{position: Position{row: rowIndex, col: existingNode.position.col + 1}, parent: existingNode}
					existingNode.right = nodeRight
					tree.nodes = append(tree.nodes, nodeRight)
				}
			}
		}
	}

	return tree
}
