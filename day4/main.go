package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// readInputPart1 splits the raw input into one barcode per line.
func readInputPart1(input string) []string {
	return strings.Fields(input)
}

// readInputPart2 joins every line of the input into a single barcode.
func readInputPart2(input string) string {
	return strings.Join(strings.Fields(input), "")
}

// works reports whether an instruction list of length l
// can produce the barcode.
func works(barcode string, l int) bool {
	//seen[g] is the color already required for group g, where group g
	//holds the positions i with i % l == g.
	seen := make([]byte, l)
	for i := 0; i < len(barcode); i++ {
		if barcode[i] == '?' {
			continue
		}
		group := i % l
		if seen[group] == 0 {
			//Case empty: means "no color yet for group"
			seen[group] = barcode[i]
		} else if seen[group] != barcode[i] { //Two different colors in the same group: l is too short
			return false
		}
	}
	return true
}

// minInstructions returns the shortest instruction list length
// that, repeated, matches every readable color of the barcode.
func minInstructions(barcode string) int {
	//Try each list length l, from the shortest, until one works.
	for l := 1; l <= len(barcode); l++ {
		if works(barcode, l) {
			return l
		}
	}
	return 0 //only reached for an empty barcode
}

// part1 returns the total number of instructions needed to reprint
// every barcode, summing the minimum for each one.
func part1(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}
	return total
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	barcodes := readInputPart1(string(input))
	fmt.Printf("Solution part1: %d\n", part1(barcodes))
	singleBarcode := readInputPart2(string(input))
	fmt.Printf("Solution part2: %d\n", minInstructions(singleBarcode))
}
