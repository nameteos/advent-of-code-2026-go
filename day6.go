package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type MathTable struct {
	operations []Operation
}

type Operation struct {
	numbers  []Number
	operator string
}

type Number struct {
	number        int
	leftPosition  int
	rightPosition int
}

func (g *MathTable) Set(operationRow int, numberRow int, value string, leftPosition int, rightPosition int) {
	for len(g.operations) <= operationRow {
		g.operations = append(g.operations, Operation{})
	}

	value = strings.TrimSpace(value)

	if value == "*" || value == "+" {
		g.operations[operationRow].operator = value
		return
	}

	if len(g.operations[operationRow].numbers) <= numberRow {
		newRow := make([]Number, numberRow+1)
		copy(newRow, g.operations[operationRow].numbers)
		g.operations[operationRow].numbers = newRow
	}

	number, err := strconv.Atoi(value)
	check(err)

	g.operations[operationRow].numbers[numberRow] = Number{number: number, leftPosition: leftPosition, rightPosition: rightPosition}
}

func (g *MathTable) Operate(operationIndex int) int {
	sum := 0
	operator := g.operations[operationIndex].operator
	numbers := g.operations[operationIndex].numbers

	for _, number := range numbers {
		if operator == "*" {
			if sum == 0 {
				sum = number.number
				continue
			}
			sum *= number.number
		}
		if operator == "+" {
			sum += number.number
		}
	}

	return sum
}

func (g *MathTable) ConvertCephalopodMathToHumanMath(operationIndex int) {
	operation := g.operations[operationIndex]

	furthestRightPosition := operation.numbers[0].rightPosition
	furthestLeftPosition := operation.numbers[0].leftPosition
	leftAlgined := true
	for _, number := range operation.numbers[1:] {
		if number.rightPosition >= furthestRightPosition {
			furthestRightPosition = number.rightPosition
		}
		if number.leftPosition <= furthestLeftPosition {
			furthestLeftPosition = number.leftPosition
		}
		if operation.numbers[0].leftPosition != number.leftPosition {
			leftAlgined = false
		}
	}

	var newNumbers [4]string
	numFromRight := 1
	newIndex := 0
	for i := furthestRightPosition; i > furthestLeftPosition; i-- {
		for _, number := range operation.numbers {
			if number.rightPosition >= i {
				numberStr := strconv.Itoa(number.number)
				digitIndex := len(numberStr) - numFromRight
				if leftAlgined {
					digitIndex = furthestRightPosition - furthestLeftPosition - numFromRight
				}
				if digitIndex < 0 {
					continue
				}
				if digitIndex+1 > len(numberStr) {
					fmt.Printf("Bad bounds")
					panic("stop")
				}

				digitChar := numberStr[digitIndex : digitIndex+1]

				newNumbers[newIndex] += digitChar
			}
		}

		numFromRight++
		newIndex++
	}

	var newNumberObjects []Number
	for _, numberString := range newNumbers {
		if numberString == "" {
			continue
		}
		number, err := strconv.Atoi(numberString)
		check(err)
		newNumberObjects = append(newNumberObjects, Number{number, -1, -1})
	}

	g.operations[operationIndex].numbers = newNumberObjects
}

func day6() {
	file, err := os.Open("files/day6/input")
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	var rows [5]string

	// Save all the rows as byte arrays
	for i := 0; i < len(rows); i++ {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		rows[i] = string(byteLine)
	}

	grid := populateTable(rows)
	sum := 0
	for i, _ := range grid.operations {
		grid.ConvertCephalopodMathToHumanMath(i)
		sum += grid.Operate(i)
	}

	fmt.Println("Sum", sum)
}

func populateTable(rows [5]string) MathTable {
	var grid MathTable

	for rowIndex, row := range rows {
		numberIndex := 0
		for charIndex, char := range row {
			if char == ' ' || charIndex == len(row)-1 {
				if charIndex > 0 && row[charIndex-1] == ' ' {
					continue
				}
				rightSeperatorCharIndex := charIndex
				leftSeperatorCharIndex := 0
				for i := rightSeperatorCharIndex - 1; i >= 0; i-- {
					if row[i] == ' ' {
						leftSeperatorCharIndex = i + 1
						break
					}
					if i == 0 {
						leftSeperatorCharIndex = i
						break
					}
				}
				numStr := row[leftSeperatorCharIndex:rightSeperatorCharIndex]

				grid.Set(numberIndex, rowIndex, numStr, leftSeperatorCharIndex, rightSeperatorCharIndex)
				numberIndex++
			}
		}
	}

	return grid
}
