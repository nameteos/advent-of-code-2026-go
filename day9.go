package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Coordinate struct {
	x int
	y int
}

type Rectangle struct {
	length          int
	height          int
	topLeftPosition Coordinate
}

func (sq *Rectangle) area() int {
	return sq.length * sq.height
}

func day9() {

	coordinates := getCoordinates("files/day9/input")

	grid := createTileGrid(coordinates)
	fmt.Printf("Grid size: %d x %d\n", len(grid[0]), len(grid))
	fmt.Println("Fill grid")
	grid = fillGridWithGreens(grid)
	fmt.Println("Get squares")
	squares := getSquaresFromCoordinates(coordinates, grid)

	//for _, y := range grid {
	//	for _, x := range y {
	//		fmt.Printf("%c", x)
	//	}
	//	fmt.Print("\n")
	//}

	if len(squares) > 0 {
		rect := squares[0]
		fmt.Printf("Largest Rectangle: %d (width=%d, height=%d, pos=(%d,%d))\n",
			rect.area(), rect.length, rect.height, rect.topLeftPosition.x, rect.topLeftPosition.y)
	} else {
		fmt.Println("No rectangles found")
	}
}

func getSquaresFromCoordinates(coordinates []*Coordinate, grid [][]byte) []Rectangle {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return []Rectangle{}
	}

	height := len(grid)
	width := len(grid[0])

	// Build a 2D prefix sum for fast rectangle validation
	// prefixSum[y][x] = count of non-'.' tiles in rectangle from (0,0) to (y-1,x-1)
	prefixSum := make([][]int, height+1)
	for i := range prefixSum {
		prefixSum[i] = make([]int, width+1)
	}

	for y := 1; y <= height; y++ {
		for x := 1; x <= width; x++ {
			count := 0
			if grid[y-1][x-1] != '.' {
				count = 1
			}
			prefixSum[y][x] = prefixSum[y-1][x] + prefixSum[y][x-1] - prefixSum[y-1][x-1] + count
		}
	}

	// Function to check if a rectangle is valid (no '.' tiles) in O(1)
	isValidRect := func(x1, y1, x2, y2 int) bool {
		width := x2 - x1 + 1
		height := y2 - y1 + 1
		expectedCount := width * height
		actualCount := prefixSum[y2+1][x2+1] - prefixSum[y1][x2+1] - prefixSum[y2+1][x1] + prefixSum[y1][x1]
		return actualCount == expectedCount
	}

	var maxRect Rectangle
	maxArea := 0

	// Check all pairs of coordinates as potential rectangle corners
	for i := 0; i < len(coordinates); i++ {
		for j := i + 1; j < len(coordinates); j++ {
			coord1 := coordinates[i]
			coord2 := coordinates[j]

			x1, x2 := coord1.x, coord2.x
			if x1 > x2 {
				x1, x2 = x2, x1
			}

			y1, y2 := coord1.y, coord2.y
			if y1 > y2 {
				y1, y2 = y2, y1
			}

			area := (x2 - x1 + 1) * (y2 - y1 + 1)

			// Skip if this rectangle can't beat current max
			if area <= maxArea {
				continue
			}

			// Check if rectangle is valid using O(1) prefix sum query
			if isValidRect(x1, y1, x2, y2) {
				maxArea = area
				maxRect = Rectangle{x2 - x1 + 1, y2 - y1 + 1, Coordinate{x1, y1}}
			}
		}
	}

	return []Rectangle{maxRect}
}

func createTileGrid(coordinates []*Coordinate) [][]byte {
	furthestXpos := 0
	furthestYpos := 0
	for _, coordinate := range coordinates {
		if coordinate.x > furthestXpos {
			furthestXpos = coordinate.x
		}
		if coordinate.y > furthestYpos {
			furthestYpos = coordinate.y
		}
	}

	grid := make([][]byte, furthestYpos+1)
	for y := 0; y < len(grid); y++ {
		grid[y] = make([]byte, furthestXpos+1)
		for x := 0; x < len(grid[y]); x++ {
			grid[y][x] = '.'
		}
	}

	// Draw lines between consecutive coordinates to form the complete boundary
	for i := 0; i < len(coordinates); i++ {
		from := coordinates[i]
		to := coordinates[(i+1)%len(coordinates)] // Wrap around to close the loop

		// Draw horizontal line
		if from.y == to.y {
			x1, x2 := from.x, to.x
			if x1 > x2 {
				x1, x2 = x2, x1
			}
			for x := x1; x <= x2; x++ {
				grid[from.y][x] = '#'
			}
		} else if from.x == to.x {
			// Draw vertical line
			y1, y2 := from.y, to.y
			if y1 > y2 {
				y1, y2 = y2, y1
			}
			for y := y1; y <= y2; y++ {
				grid[y][from.x] = '#'
			}
		}
	}

	return grid
}

func fillGridWithGreens(grid [][]byte) [][]byte {
	height := len(grid)
	if height == 0 {
		return grid
	}
	width := len(grid[0])

	// First, trace the path and mark all positions on the path
	// The coordinates form a connected path where adjacent coordinates are on same row or column

	// Use scanline fill: for each row, fill between pairs of boundary crossings
	for y := 0; y < height; y++ {
		inside := false
		lastBoundary := byte('.')

		for x := 0; x < width; x++ {
			if grid[y][x] == '#' {
				// Check if this is a vertical boundary crossing
				// Look at neighbors above and below
				hasAbove := y > 0 && grid[y-1][x] == '#'
				hasBelow := y < height-1 && grid[y+1][x] == '#'

				// If the boundary goes up-down, we cross it
				// If it's just a corner or horizontal segment, handle carefully
				if hasAbove && hasBelow {
					// Vertical boundary - toggle inside/outside
					inside = !inside
				} else if hasAbove || hasBelow {
					// Corner or start/end of vertical - track which direction
					if lastBoundary == '.' {
						lastBoundary = '!'
						if hasAbove {
							lastBoundary = 'U'
						} else {
							lastBoundary = 'D'
						}
					} else {
						// Complete the corner
						if (lastBoundary == 'U' && hasBelow) || (lastBoundary == 'D' && hasAbove) {
							// U-turn corner, toggle
							inside = !inside
						}
						// Otherwise L-turn corner, don't toggle
						lastBoundary = '.'
					}
				}
				grid[y][x] = '#' // Keep the boundary marker
			} else if inside {
				grid[y][x] = 'X'
			}
		}
	}

	return grid
}

func getCoordinates(filepath string) []*Coordinate {
	file, err := os.Open(filepath)
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	coordinateList := make([]*Coordinate, 0)
	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		line := string(byteLine)
		line = strings.Replace(line, "\n", "", -1)
		coordinates := strings.Split(line, ",")

		x, err := strconv.Atoi(coordinates[0])
		check(err)
		y, err := strconv.Atoi(coordinates[1])
		check(err)

		coordinate := Coordinate{x, y}
		coordinateList = append(coordinateList, &coordinate)
	}

	return coordinateList
}
