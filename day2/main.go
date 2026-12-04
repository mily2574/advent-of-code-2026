package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// The color patter
const waypoints = "roygbv"

func readInput(input string) string {
	return strings.Join(strings.Fields(input), "")
}

func distance(start, end int) int {
	d := ((end-start)%6 + 6) % 6
	if d == 0 {
		d = 6
	}
	return d
}

// Reorders the istruction so that each step makes the robot travel as far as possibile.
func rearrange(program string) string {
	//Count the frequency of waypoint in the program
	var counts [6]int
	for i := 0; i < len(program); i++ {
		counts[strings.IndexByte(waypoints, program[i])]++
	}
	newProg := make([]byte, 0, len(program))
	current := 0 //Robot starts at a red waypoint
	for i := 0; i < len(program); i++ {
		bestColour, bestDist := -1, 0
		for c := 0; c < 6; c++ {
			if counts[c] == 0 {
				continue
			}
			if d := distance(current, c); d > bestDist {
				bestColour, bestDist = c, d
			}
		}
		counts[bestColour]--
		newProg = append(newProg, waypoints[bestColour])
		current = bestColour
	}
	return string(newProg)
}

func totalDistance(program string) int {
	current := 0 //Robot starts at a red waypoint
	total := 0
	for i := 0; i < len(program); i++ {
		nextColor := strings.IndexByte(waypoints, program[i])
		total += distance(current, nextColor)
		current = nextColor
	}
	return total
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	program := readInput(string(input))
	//Part1: follow the original program
	fmt.Printf("Solution part1: %d\n", totalDistance(program))
	//Part2: follow the program's rearrangement
	fmt.Printf("Solution part2: %d\n", totalDistance(rearrange(program)))
}
