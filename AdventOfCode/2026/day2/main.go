package main

import (
	_ "embed"
	"fmt"
)

//go:embed sample.txt
var fileSampleInput string

//go:embed input.txt
var fileInput string

func main() {
	input := getInput(true)
	part1(input)
	part2(input)
}

func part1(input string) {
	waypoints := []rune("roygbv")

	steps := 0

	i := 0

WAYPOINT:
	for _, waypoint := range input {
		if waypoint == '\n' {
			break
		}

		for {
			i = ((i + 1) % len(waypoints))
			steps++
			if waypoints[i] == waypoint {
				continue WAYPOINT
			}
		}
	}

	fmt.Printf("RES: %d\n", steps)
}

func part2(input string) {
	waypoints := []byte("roygbv")

	i := 0
	for range input {
		if waypoints[i] == input[0] {
			break
		}
		i++
	}


  for j := i, count := 0; count < len(waypoints) ; j = ((j + 1) % len(waypoints)) {
    
	}

	fmt.Println(i)

	fmt.Printf("RES: %d\n", 0)
}

func getInput(isSample bool) string {
	if isSample {
		return fileSampleInput
	}

	return fileInput
}
