package main

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

type IntSet map[int]struct{}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func getRange(input string) (int, int) {
	orderRangeSplit := strings.SplitN(input, "-", 2)

	start, err := strconv.Atoi(orderRangeSplit[0])
	check(err)
	end, err := strconv.Atoi(orderRangeSplit[1])
	check(err)

	return start, end
}

func createGrid(filepath string) [][]string {
	file, err := os.Open(filepath)
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	array := make([][]string, 0)
	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		line := string(byteLine)
		line = strings.Replace(line, "\n", "", -1)
		columns := strings.Split(line, "")

		array = append(array, columns)
	}

	return array
}

func createCommaSeperatedGrid(filepath string) [][]string {
	file, err := os.Open(filepath)
	check(err)
	defer file.Close()
	reader := bufio.NewReader(file)

	array := make([][]string, 0)
	for {
		byteLine, err := reader.ReadBytes('\n')
		if err == io.EOF {
			break
		}

		line := string(byteLine)
		line = strings.Replace(line, "\n", "", -1)
		columns := strings.Split(line, ",")

		array = append(array, columns)
	}

	return array
}
