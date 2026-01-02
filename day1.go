package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func day1() {
	file, err := os.Open("files/day1/input")
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	zeroCount := 0
	maxPosition := 99
	totalDials := maxPosition + 1
	currentPosition := 50

	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		line := string(byteLine)
		direction := line[0:1]
		amountString := strings.Replace(line[1:], "\n", "", -1)
		amount, err := strconv.Atoi(amountString)
		check(err)

		for amount > maxPosition {
			amount -= totalDials
			zeroCount++
		}

		startPosition := currentPosition

		if direction == "R" {
			currentPosition = currentPosition + amount
		} else if direction == "L" {
			currentPosition = currentPosition - amount
		} else {
			panic("Invalid direction")
		}

		if currentPosition > maxPosition {
			currentPosition = currentPosition - totalDials
			zeroCount++
		} else if currentPosition < 0 {
			currentPosition = currentPosition + totalDials
			if startPosition > 0 {
				zeroCount++
			}
		} else if currentPosition == 0 {
			zeroCount++
		}

		fmt.Println("Current dial position:", currentPosition)
	}

	fmt.Println("Zeros:", zeroCount)
}
