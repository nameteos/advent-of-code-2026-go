package main

import (
	"fmt"
)

func day4() {
	grid := createGrid("files/day4/input")
	totalRemoved := 0

	for {
		var removed int
		grid, removed = removeRolls(grid)
		if removed == 0 {
			break
		}

		totalRemoved += removed
	}

	fmt.Println("removed ", totalRemoved)
}

func removeRolls(grid [][]string) ([][]string, int) {
	removed := 0
	for row := range grid {
		for column, value := range grid[row] {
			if value != "@" {
				continue
			}

			rolls := 0
			neighbors := []string{
				getNeighbor(grid, row, column-1),   // left
				getNeighbor(grid, row, column+1),   // right
				getNeighbor(grid, row-1, column-1), // topLeft
				getNeighbor(grid, row-1, column),   // top
				getNeighbor(grid, row-1, column+1), // topRight
				getNeighbor(grid, row+1, column-1), // bottomLeft
				getNeighbor(grid, row+1, column),   // bottom
				getNeighbor(grid, row+1, column+1), // bottomRight
			}
			for _, neighbor := range neighbors {
				if neighbor == "@" {
					rolls++
				}
			}
			if rolls < 4 {
				removed++
				grid[row][column] = "x"
			}
		}
	}

	return grid, removed
}

func getNeighbor(grid [][]string, row int, col int) string {
	if row < 0 || row >= len(grid) {
		return "."
	}
	if col < 0 || col >= len(grid[row]) {
		return "."
	}

	return grid[row][col]
}
