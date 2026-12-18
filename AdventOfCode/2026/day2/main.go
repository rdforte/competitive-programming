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
	program := strings.TrimSpace(getInput(false))
	part1(program)
	part2(program)
}

func part1(program string) {
	waypoints := []rune("roygbv")

	steps := 0

	i := 0

WAYPOINT:
	for _, pro := range program {
		for {
			i = ((i + 1) % len(waypoints))
			steps++
			if waypoints[i] == pro {
				continue WAYPOINT
			}
		}
	}

	fmt.Printf("RES: %d\n", steps)
}

func part2(program string) {
	waypoints := []byte("roygbv")

	pro := make([]rune, 0, len(program))

OUTER:
	for i := 0; ; i = (i + (len(waypoints) - 1)) % len(waypoints) {
		w := rune(waypoints[i])
		for _, p := range program {

			if w == p {
				pro = append(pro, p)
			}

			if len(pro) == len(program) {
				break OUTER
			}
		}
	}

	part1(string(pro))
}

func getInput(isSample bool) string {
	if isSample {
		return fileSampleInput
	}

	return fileInput
}
