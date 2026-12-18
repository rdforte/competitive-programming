package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed sample.txt
var fileSampleInput string

//go:embed input.txt
var fileInput string

func main() {
	input := getInput(false)
	part1(input)
	part2(input)
}

func part1(input string) {
	numCount := make(map[int]int)

	for line := range strings.Lines(input) {
		num, _ := strconv.Atoi(strings.TrimSpace(line))
		numCount[num]++
	}

	pairs := make([][]int, 0, len(numCount))
	for k, v := range numCount {
		pairs = append(pairs, []int{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i][1] > pairs[j][1]
	})

	fmt.Printf("RES: %d\n", pairs[0][0]*pairs[1][0]*pairs[2][0])
}

func part2(input string) {
	numCount := make(map[int]int)

	for line := range strings.Lines(input) {
		num, _ := strconv.Atoi(strings.TrimSpace(line))
		numCount[num]++
	}

	pairs := make([][]int, 0, len(numCount))
	for k, v := range numCount {
		pairs = append(pairs, []int{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i][1] < pairs[j][1]
	})

	fmt.Printf("RES: %d\n", pairs[0][0]*pairs[1][0]*pairs[2][0])
}

func getInput(isSample bool) string {
	if isSample {
		return fileSampleInput
	}

	return fileInput
}
