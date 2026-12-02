package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

func arrageMap(oldMap map[int]int) map[int][]int {
	newMap := make(map[int][]int)
	for oldKey, oldValue := range oldMap {
		newMap[oldValue] = append(newMap[oldValue], oldKey)
	}
	return newMap
}
func findThreeIDs(frequencies []int, counts map[int][]int) []int {
	nextIndex := make(map[int]int)
	var threeIDs []int
	for _, f := range frequencies {
		ids := counts[f]
		indexs := nextIndex[f]
		if indexs < len(ids) {
			threeIDs = append(threeIDs, ids[indexs])
			nextIndex[f] = indexs + 1
		}
	}
	return threeIDs
}
func productOfIDs(nums []int) int {
	prod := 1
	for _, elem := range nums {
		prod *= elem
	}
	return prod
}
func parts(input string) (sol1 int, sol2 int) {
	scanner := bufio.NewScanner(strings.NewReader(input))
	//Creation of map with key is ID and value is its frequencies
	IDs := make(map[int]int)
	for scanner.Scan() {
		id, _ := strconv.Atoi(scanner.Text())
		IDs[id]++
	}
	//Creation of frequencies: it's a slice from IDs
	frequencies := []int{}
	for id := range IDs {
		frequencies = append(frequencies, IDs[id])
	}
	sort.Ints(frequencies)

	//Change the old map to a new map:	map[frequency:[ids]]
	counts := arrageMap(IDs)

	//Part1: Identify the three IDs with the highest frequency then multiply them together and return the result
	threeMostIDs := findThreeIDs(frequencies[len(frequencies)-3:], counts)

	//Part2: Identify the three IDs with the lowest frequency then multiply them together and return the result
	threeLeastIDs := findThreeIDs(frequencies[:3], counts)

	return productOfIDs(threeMostIDs), productOfIDs(threeLeastIDs)
}
func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	sol1, sol2 := parts(string(input))
	fmt.Printf("Solution part1: %d\n", sol1)
	fmt.Printf("Solution part2: %d\n", sol2)
}
