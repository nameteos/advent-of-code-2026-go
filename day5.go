package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type IntRange struct {
	Start int
	End   int
}

var ranges []IntRange

func day5() {
	file, err := os.Open("files/day5/input")
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}
		line := string(byteLine)
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}

		addRange(line)
	}

	amount := 0
	for _, value := range ranges {
		amount += value.End - value.Start + 1
	}

	fmt.Println("Total amount", amount)
}

// Add range to the ranges, but merge overlapping ranges.
func addRange(line string) {
	lowerRange, upperRange := getRange(line)
	var overlappingRanges []IntRange

	for i := len(ranges) - 1; i >= 0; i-- {
		if (lowerRange >= ranges[i].Start && lowerRange <= ranges[i].End) || // potentially overlapping on the right side
			(upperRange >= ranges[i].Start && upperRange <= ranges[i].End) || // potentially overlapping on the left side
			(lowerRange <= ranges[i].Start && upperRange >= ranges[i].End) { // completely overlapping
			overlappingRanges = append(overlappingRanges, ranges[i])
			ranges = append(ranges[:i], ranges[i+1:]...)
		}
	}

	for _, value := range overlappingRanges {
		if value.Start < lowerRange {
			lowerRange = value.Start
		}
		if value.End > upperRange {
			upperRange = value.End
		}
	}

	ranges = append(ranges, IntRange{lowerRange, upperRange})
}

// part 1
//	for {
//		byteLine, err := reader.ReadBytes('\n')
//		if err == io.EOF {
//			break
//		}
//
//		line := string(byteLine)
//		line = strings.TrimSpace(line)
//		lineInt, err := strconv.Atoi(line)
//		check(err)
//
//		if hasMatchWithRanges(lineInt) {
//			matches++
//		}
//	}
//
//	fmt.Println("Matches :", matches)
//}
//
//func hasMatchWithRanges(number int) bool {
//	for _, value := range ranges {
//		if number >= value.Start && number <= value.End {
//			return true
//		}
//	}
//
//	return false
//}
