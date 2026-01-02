package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Machine struct {
	indicatorLightDiagram  []bool
	buttonWiringSchematics [][]int
	joltageRequirements    []int
}

// stateToString creates a unique key for the map
func stateToString(state []int) string {
	var sb strings.Builder
	for _, v := range state {
		sb.WriteString(strconv.Itoa(v))
		sb.WriteString(",")
	}
	return sb.String()
}

// hashState converts the current counters into a unique uint64
func hashState(state []int) uint64 {
	var h uint64
	for _, v := range state {
		h = h*37 + uint64(v)
	}
	return h
}

func (m Machine) solve() int {
	// todo

	return 0
}

func day10() {
	machines := createMachines("files/day10/input")

	fewestPresses := 0
	for _, machine := range machines {
		fewestPresses += machine.solve()
	}

	fmt.Println(fewestPresses)
}

func createMachines(filePath string) []Machine {
	file, mainErr := os.Open(filePath)
	check(mainErr)
	defer file.Close()
	reader := bufio.NewReader(file)

	machines := make([]Machine, 0)
	for {
		byteLine, lineErr := reader.ReadBytes('\n')
		if lineErr == io.EOF {
			break
		}

		line := string(byteLine)
		line = strings.Replace(line, "\n", "", -1)
		chars := strings.Split(line, "")

		var indicatorLightDiagram []bool
		var buttonWiringSchematics [][]int
		var joltageRequirements []int

		var indicatorLightDiagramEndPosition int
		var buttonWiringSchematicsEndPosition int

		for charIndex, char := range chars {
			if char == "]" {
				indicatorLightDiagramEndPosition = charIndex
			}

			if char == "{" {
				buttonWiringSchematicsEndPosition = charIndex - 1
			}
		}

		for i := 1; i < indicatorLightDiagramEndPosition; i++ {
			light := false
			if line[i] == '#' {
				light = true
			}
			indicatorLightDiagram = append(indicatorLightDiagram, light)
		}

		schematicsStrings := strings.Split(line[indicatorLightDiagramEndPosition+2:buttonWiringSchematicsEndPosition], " ")
		for _, schematicString := range schematicsStrings {
			schematicArray := convertCommaSeperatedStringToArray(schematicString[1 : len(schematicString)-1])
			buttonWiringSchematics = append(buttonWiringSchematics, schematicArray)
		}

		joltageRequirements = convertCommaSeperatedStringToArray(line[buttonWiringSchematicsEndPosition+2 : len(line)-1])

		machines = append(machines, Machine{
			indicatorLightDiagram,
			buttonWiringSchematics,
			joltageRequirements,
		})
	}

	return machines
}

func convertCommaSeperatedStringToArray(line string) []int {
	seperatedNumbers := strings.Split(line, ",")
	array := make([]int, 0)
	for _, numStr := range seperatedNumbers {
		num, err := strconv.Atoi(numStr)
		check(err)
		array = append(array, num)
	}
	return array
}
