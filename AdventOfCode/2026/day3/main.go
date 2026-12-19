package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed sample.txt
var fileSampleInput string

//go:embed input.txt
var fileInput string

func main() {
	isSample := false
	program := getInput(isSample)
	part1(program)
	part2(program)
}

func part1(program string) {
	rowsWithNewline := strings.Split(program, "\n")
	rows := rowsWithNewline[:len(rowsWithNewline)-1]

	boxCount := 0
	for r := range rows {
		for c, point := range rows[r] {
			if point == '#' { // top left of box
				for next := c + 1; next < len(rows[0]); next++ {
					if rows[r][next] == '#' { // found potential box top right
						gridSizeIdx := next - c
						if gridSizeIdx+r >= len(rows) || rows[r+gridSizeIdx][c] != '#' { // bottom left of box
							continue
						}
						if rows[r+gridSizeIdx][c+gridSizeIdx] != '#' { // bottom right corner of box
							continue
						}
						boxCount++
					}
				}
			}
		}
	}

	fmt.Printf("RES: %d\n", boxCount)
}

func part2(program string) {
}

func getInput(isSample bool) string {
	if isSample {
		return fileSampleInput
	}

	return fileInput
}
