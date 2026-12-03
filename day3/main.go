package main

import (
	"errors"
	"fmt"

	"github.com/bfayers/Advent-of-Code-2026/utils"
)

func count_trees(slice []bool) int {
	count := 0
	for _, s := range slice {
		if s == true {
			count++
		}
	}
	return count
}

type Position struct {
	x int
	y int
}

type Square struct {
	topl Position

	topr Position

	bottoml Position

	bottomr Position
}

func topr_candidate_finder(line []bool, x int, y int) []Position {
	// Find candidates for 'top right' of a square given a grid and x,y of a 'top left' candidate
	var output []Position
	if count_trees(line[x+1:]) > 0 {
		// There is at least one tree after the 'top left' position on this line
		for i := x + 1; i <= len(line)-1; i++ {
			if line[i] {
				// This is a candidate for a top right
				output = append(output, Position{
					x: i,
					y: y,
				})
			}
		}
	}
	return output
}

func square_verifier(grid [][]bool, topl Position, topr Position) (*Square, error) {
	// Function to find a Square in a grid given a top left and a top right.
	// For a square to exist given a topl and a topr there should be a tree
	// At bottoml and bottomr, since squares have equal length sides this should be easy to find
	distance_between := topr.x - topl.x
	if topr.y+distance_between > len(grid)-1 {
		return nil, errors.New("Beyond bounds")
	}
	// Given that distance bottoml and bottomr should be at topr.x,topr.y+distance and topl.x,topl.y+distance
	bottoml := Position{
		x: topl.x,
		y: topl.y + distance_between,
	}
	bottomr := Position{
		x: topr.x,
		y: topr.y + distance_between,
	}
	if grid[bottoml.y][bottoml.x] && grid[bottomr.y][bottomr.x] {
		return &Square{
			topl:    topl,
			topr:    topr,
			bottoml: bottoml,
			bottomr: bottomr,
		}, nil
	}
	return nil, errors.New("No square given candidates")
}

func part1(grid [][]bool) int {
	var output int

	for y, line := range grid {
		for x, pos := range line {
			// fmt.Printf("%d,%d %t\n", x, y, pos)
			// If this is a tree we need to hunt for squares originating here, this position will be top left of a square.
			// If there are no more lines below, or no more rows, then no point even checking
			if pos && y < len(grid)-1 && x < len(line)-1 {
				// Find candidate for top right of square
				topr_candidates := topr_candidate_finder(line, x, y)
				// fmt.Println(topr_candidates)
				// Find squares based on topl/topr
				for _, topr_candidate := range topr_candidates {
					_, err := square_verifier(grid, Position{x: x, y: y}, topr_candidate)
					if err == nil {
						output = output + 1
					}
				}
			}
		}
	}

	return output
}

func main() {
	// Load the data
	lines := utils.GetFileLines("input.txt")
	// Make a forestmap which is a [][]bool where true = #
	var grid [][]bool
	for _, line := range lines {
		var this_line []bool
		for _, char := range line {
			var is_tree bool
			is_tree = string(char) == "#"
			this_line = append(this_line, is_tree)
		}
		grid = append(grid, this_line)
	}
	// fmt.Println(grid)

	fmt.Printf("Part 1 - Amount of squares: %d\n", part1(grid))
}
