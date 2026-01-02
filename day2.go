package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func day2() {
	file, err := os.Open("files/day2/input")
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)
	var invalidIds []int

	for {
		byteOrderRange, err := reader.ReadBytes(',')
		if err == io.EOF {
			if len(byteOrderRange) == 0 {
				break
			}
		}

		orderRange := string(byteOrderRange)
		orderRange = strings.Replace(orderRange, ",", "", 1)
		orderRange = strings.Replace(orderRange, "\n", "", 1)
		start, end := getRange(orderRange)
		invalidIds = append(invalidIds, getInvalidsInRange(start, end)...)
	}

	fmt.Println("Invalids:", len(invalidIds))
	fmt.Println("Invalid sum:", getSumOfInvalidIds(invalidIds))
}

func getInvalidsInRange(start int, end int) []int {
	var invalidIds []int
	for number := start; number <= end; number++ {
		if IsInvalid(number) {
			invalidIds = append(invalidIds, number)
		}
	}

	return invalidIds
}

func IsInvalid(number int) bool {
	numberString := strconv.Itoa(number)

	for intPosition := 1; intPosition < len(numberString); intPosition++ {
		if numberString[0] == numberString[intPosition] {
			// Regex to find all of the repeating sequences, and then remove it.
			// If there is a residual string it means there was something leftover so not a fully repeating sequence.
			regex := regexp.MustCompile(regexp.QuoteMeta(numberString[0:intPosition]))
			residual := regex.ReplaceAllString(numberString, "")

			if residual == "" {
				return true
			}
		}
	}

	return false
}

func getSumOfInvalidIds(invalidIds []int) int {
	sum := 0
	for _, number := range invalidIds {
		sum += number
	}
	return sum
}
