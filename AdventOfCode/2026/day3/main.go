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

// side note how we look at the rotation is a matter of perspective. I always slant left for the rectangle
func part2(program string) {
	rowsWithNewline := strings.Split(program, "\n")
	rows := rowsWithNewline[:len(rowsWithNewline)-1]

	boxCount := 0
	for rIdx, row := range rows {
		for cIdx, point := range row {
			if point == '#' { // found top left corner

				// recurse down and left to find bottom left corner, find each # along the way and its coords
				var bottomLefts [][]int
				var traversed = make([][]bool, 0, len(rows))
				for range rows {
					traversed = append(traversed, make([]bool, len(rows[0])))
				}

				var dfs func(r, c int)
				dfs = func(r, c int) {
					if r >= len(rows) || c < 0 || traversed[r][c] {
						return
					}

					traversed[r][c] = true

					if rows[r][c] == '#' {
						bottomLefts = append(bottomLefts, []int{r, c})
					}

					dfs(r+1, c)
					dfs(r, c-1)
				}

				dfs(rIdx+1, cIdx)

				for _, coords := range bottomLefts {
					r, c := coords[0], coords[1]
					rowDiff := r - rIdx
					colDiff := cIdx - c

					// check top right
					topRightRIdx := rIdx + colDiff
					topRightCIdx := cIdx + rowDiff

					if topRightRIdx >= len(rows) || topRightCIdx >= len(row) {
						continue
					}
					if rows[topRightRIdx][topRightCIdx] != '#' {
						continue
					}

					// check bottom right
					bottomRightRIdx := topRightRIdx + rowDiff
					bottomRightCIdx := topRightCIdx - colDiff

					if bottomRightRIdx >= len(rows) || bottomRightCIdx >= len(row) {
						continue
					}
					if rows[bottomRightRIdx][bottomRightCIdx] != '#' {
						continue
					}

					boxCount++
				}
			}
		}
	}

	fmt.Printf("RES: %d\n", boxCount)
}

func getInput(isSample bool) string {
	if isSample {
		return fileSampleInput
	}

	return fileInput
}
