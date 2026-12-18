package main

func main() {
	println(countServers([][]int{
		{1},
		{0},
	}) == 0)

	println(countServers([][]int{
		{1, 0},
		{0, 1},
	}) == 0)

	println(countServers([][]int{
		{1, 0},
		{1, 1},
	}) == 3)

	println(countServers([][]int{
		{1, 0, 0, 1, 0},
		{0, 0, 0, 0, 0},
		{0, 0, 0, 1, 0},
	}) == 3)

	println(countServers([][]int{
		{1, 1, 0, 0},
		{0, 0, 1, 0},
		{0, 0, 1, 0},
		{0, 0, 0, 1},
	}) == 4)
}

func countServers(grid [][]int) int {
	dirs := [][]int{
		{0, 1}, // right
		{1, 0}, // down
	}

	numRows := len(grid)
	numCols := len(grid[0])

	total := 0
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == 0 {
				continue
			}

			var recurse func(row, col int, dir []int) int
			recurse = func(row, col int, dir []int) int {
				nextRow, nextCol := row+dir[0], col+dir[1]

				if nextRow < 0 || nextRow >= numRows || nextCol < 0 || nextCol >= numCols {
					return 0
				}

				count := 0

				if grid[nextRow][nextCol] == 1 {
					grid[nextRow][nextCol] = 0
					count = 1
					for _, nextDir := range dirs {
						count += recurse(nextRow, nextCol, nextDir)
					}
				} else {
					count += recurse(nextRow, nextCol, dir)
				}

				return count
			}

			curCount := recurse(r, c, []int{0, 0})
			if curCount > 1 {
				total += curCount
			}
		}
	}

	return total
}
