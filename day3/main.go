package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Read input and creation of grid ([][]byte)
func readGrid(input string) [][]byte {
	var grid [][]byte
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		grid = append(grid, []byte(scanner.Text()))
	}
	return grid
}

// Count how many grid-aligned squares have a tree on all four corners
func part1(grid [][]byte) int {
	squares := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}
			for l := 1; (l <= len(grid[r])-1-c) && (l <= len(grid)-1-r); l++ {
				DownLeft := (r + l)
				UpRight := (c + l)
				if grid[r][UpRight] == '#' && grid[DownLeft][c] == '#' && grid[DownLeft][UpRight] == '#' {
					squares++
				}
			}
		}
	}
	return squares
}

// Row and col is inside of the grid and there's a tree
func isTree(grid [][]byte, r, c int) bool {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) {
		return false //outside of the grid
	}
	return grid[r][c] == '#'
}

// Count how many squares, rotated or not have a tree on all four corners
func part2(grid [][]byte) int {
	squares := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '#' {
				continue
			}
			for a := 1; a < len(grid); a++ {
				for b := 0; b < len(grid[0]); b++ {
					secondTree := isTree(grid, r+a, c+b)
					threeTree := isTree(grid, r+a+b, c+b-a)
					fourTree := isTree(grid, r+b, c-a)
					if secondTree && threeTree && fourTree {
						squares++
					}
				}
			}
		}
	}
	return squares
}
func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	grid := readGrid(string(input))
	fmt.Println("Solution part1:", part1(grid))
	fmt.Println("Solution part2:", part2(grid))
}
