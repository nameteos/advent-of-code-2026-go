package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

type Playground struct {
	junctionBoxes []*JunctionBox
}

type JunctionBox struct {
	x     int
	y     int
	z     int
	group int
}

type JunctionBoxPair struct {
	box1     *JunctionBox
	box2     *JunctionBox
	distance float64
}

func day8() {
	grid := createCommaSeperatedGrid("files/day8/input")
	playground := buildPlayground(grid)

	pairs := make(map[string]JunctionBoxPair)
	for _, box := range playground.junctionBoxes {
		for key, value := range playground.getPairs(box) {
			if _, exists := pairs[key]; !exists {
				pairs[key] = value
			}
		}
	}

	filteredPairs := orderAnderFilter(pairs)
	groups := makeGroups(filteredPairs)

	sort.Slice(groups, func(i, j int) bool {
		return len(groups[i]) > len(groups[j])
	})
	for i, group := range groups {
		if len(group) > 0 {
			fmt.Printf("Group %d: %d boxes \n", i+1, len(group))
		}
	}
	fmt.Printf("3 biggest group lengths multiplied: %d\n", len(groups[0])*len(groups[1])*len(groups[2]))
}

func makeGroups(pairs []JunctionBoxPair) [][]*JunctionBox {
	var groups [][]*JunctionBox

	for _, pair := range pairs {
		if pair.box1.group != -1 && pair.box2.group == -1 {
			groups[pair.box1.group] = append(groups[pair.box1.group], pair.box2)
			pair.box2.group = pair.box1.group
		} else if pair.box2.group != -1 && pair.box1.group == -1 {
			groups[pair.box2.group] = append(groups[pair.box2.group], pair.box1)
			pair.box1.group = pair.box2.group
		} else if pair.box1.group == -1 && pair.box2.group == -1 {
			groups = append(groups, []*JunctionBox{pair.box1, pair.box2})
			pair.box1.group = len(groups) - 1
			pair.box2.group = len(groups) - 1
		} else if pair.box1.group != -1 && pair.box2.group != -1 && pair.box1.group != pair.box2.group {
			groups[pair.box1.group] = append(groups[pair.box1.group], groups[pair.box2.group]...)
			groups[pair.box2.group] = nil
			for _, box := range groups[pair.box1.group] {
				box.group = pair.box1.group
			}
		}
		if len(groups[pair.box1.group]) == 1000 {
			fmt.Printf(
				"Group %d has 1000 boxes!\nBox 1 x=%d; Box 2 x=%d \nAnwser: %d \n",
				pair.box1.group, pair.box1.x, pair.box2.x, pair.box1.x*pair.box2.x)
			break
		}
	}

	return groups
}

func orderAnderFilter(pairs map[string]JunctionBoxPair) []JunctionBoxPair {
	newPairs := make([]JunctionBoxPair, len(pairs))
	i := 0
	for _, v := range pairs {
		newPairs[i] = v
		i++
	}
	sort.Slice(newPairs, func(i, j int) bool {
		return newPairs[i].distance < newPairs[j].distance
	})

	// part 1:
	// return newPairs[:1000]

	return newPairs[:6000]
}

func (p *Playground) calculateEuclideanDistance(point1, point2 *JunctionBox) float64 {
	dx := float64(point1.x - point2.x)
	dy := float64(point1.y - point2.y)
	dz := float64(point1.z - point2.z)

	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func (p *Playground) getNearestNeighbour(box *JunctionBox, boxes []*JunctionBox) (float64, *JunctionBox) {
	shortestDistance := 100000.0
	var nearestNeighbour *JunctionBox
	for i := 0; i < len(p.junctionBoxes); i++ {
		if boxes[i] == box {
			continue
		}
		distance := p.calculateEuclideanDistance(box, boxes[i])
		if distance < shortestDistance {
			shortestDistance = distance
			nearestNeighbour = p.junctionBoxes[i]
		}
	}

	return shortestDistance, nearestNeighbour
}

func (p *Playground) getPairs(box *JunctionBox) map[string]JunctionBoxPair {
	pairs := make(map[string]JunctionBoxPair, len(p.junctionBoxes))
	boxes := p.junctionBoxes
	for i := 0; i < len(p.junctionBoxes); i++ {
		if boxes[i] == box {
			continue
		}
		distance := p.calculateEuclideanDistance(box, boxes[i])
		box1string := fmt.Sprintf("%p", box)
		box2string := fmt.Sprintf("%p", p.junctionBoxes[i])
		var key string
		if box1string < box2string {
			key = box1string + box2string
		} else {
			key = box2string + box1string
		}

		pairs[key] = JunctionBoxPair{box, boxes[i], distance}
	}

	return pairs
}

func (p *Playground) populatePairs() []JunctionBoxPair {
	var pairs []JunctionBoxPair
	for i := 0; i < len(p.junctionBoxes); i++ {
		distance, neighbour := p.getNearestNeighbour(p.junctionBoxes[i], p.junctionBoxes)
		pairs = append(pairs, JunctionBoxPair{p.junctionBoxes[i], neighbour, distance})
	}

	return pairs
}

func buildPlayground(grid [][]string) Playground {
	var playground Playground
	for _, row := range grid {
		x, err := strconv.Atoi(row[0])
		check(err)
		y, err := strconv.Atoi(row[1])
		check(err)
		z, err := strconv.Atoi(row[2])
		check(err)
		playground.junctionBoxes = append(playground.junctionBoxes, &JunctionBox{x, y, z, -1})
	}

	return playground
}
