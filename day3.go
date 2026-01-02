package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func day3() {
	file, err := os.Open("files/day3/input")
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	totalJoltage := 0

	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		line := string(byteLine)
		line = strings.Replace(line, "\n", "", -1)

		totalJoltage += getJoltage(line)
	}

	fmt.Println("Total Joltage:", totalJoltage)
}

func getJoltage(line string) int {
	joltageString := recursiveJoltageLookup(line, 0, 11)
	joltage, err := strconv.Atoi(joltageString)
	check(err)

	return joltage
}

func recursiveJoltageLookup(line string, startIndex int, cutoff int) string {
	if cutoff < 0 {
		return ""
	}
	highestNumber := -1
	highestNumberIndex := -1

	// First we check for the first occurence of the highest number, except for the last N numbers
	for i := startIndex; i < len(line)-cutoff; i++ {
		num, err := strconv.Atoi(string(line[i]))
		check(err)

		if num > highestNumber {
			highestNumber = num
			highestNumberIndex = i
		}
	}

	if highestNumberIndex == -1 {
		return ""
	}

	highestNumberStr := strconv.Itoa(highestNumber)
	nextStartIndex := highestNumberIndex + 1
	cutoff -= 1

	return highestNumberStr + recursiveJoltageLookup(line, nextStartIndex, cutoff)
}
