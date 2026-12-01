package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"

	"github.com/bfayers/Advent-of-Code-2026/utils"
)

func get_most_common_elements(containers []int) map[int]int {
	output := make(map[int]int)
	for _, el := range containers {
		keys := slices.Sorted(maps.Keys(output))
		if slices.Contains(keys, el) {
			output[el] = output[el] + 1
		} else {
			output[el] = 1
		}
	}
	return output
}

func inverse_most_common(most_common map[int]int) map[int][]int {
	output := make(map[int][]int)
	for k, v := range most_common {
		keys := slices.Sorted(maps.Keys(output))
		if slices.Contains(keys, v) {
			output[v] = append(output[v], k)
		} else {
			output[v] = []int{k}
		}
	}
	return output
}

func part1_2(containers []int) (int, int) {
	// We need to find the 3 most common elements and multiply them
	most_common := get_most_common_elements(containers)
	sorted_values := slices.Sorted(maps.Values(most_common))
	top_three_values := sorted_values[len(sorted_values)-3:]
	// For part 2 we actually have to find the 3 least common instead of most common
	bottom_three_values := sorted_values[0:3]

	// Get the inverse in a map[int][]int
	inverse := inverse_most_common(most_common)

	output_p1 := 1
	var added []int
	for _, v := range top_three_values {
		if slices.Contains(added, v) {
			continue
		}
		for _, vv := range inverse[v] {
			output_p1 = output_p1 * vv
			added = append(added, v)
		}
	}

	// Process part 2
	output_p2 := 1
	// Empty added so we start blank again
	added = nil
	for _, v := range bottom_three_values {
		if slices.Contains(added, v) {
			continue
		}
		for _, vv := range inverse[v] {
			output_p2 = output_p2 * vv
			added = append(added, v)
		}
	}

	return output_p1, output_p2
}

func main() {
	// Load the data
	lines := utils.GetFileLines("input.txt")
	// Define regex to get the numbers
	number_re := regexp.MustCompile("[0-9]+")
	var containers []int

	for _, line := range lines {
		number, err := strconv.Atoi(number_re.FindString(line))
		if err != nil {
			fmt.Println("Error converting number:", err)
			continue
		}
		containers = append(containers, number)
	}

	// Part 1 & 2
	p1, p2 := part1_2(containers)
	fmt.Printf("Part 1 - Multiplied 3 most common IDs: %d\nPart 2 - Multiplied 3 least common IDs: %d\n", p1, p2)
}
