package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bfayers/Advent-of-Code-2026/utils"
)

func count_strings(slice []string, target string) int {
	count := 0
	for _, s := range slice {
		if s == target {
			count++
		}
	}
	return count
}

func find_distance(current string, target string) int {
	waypoints := []string{"r", "o", "y", "g", "b", "v"}

	// If the instruction is to go to the next waypoint of the same one we're currently on then we can just not move, but add 6 to the count
	if current == target {
		return 6
	}
	// Otherwise we need to do some calculations
	// Get position of target & current
	pos := slices.Index(waypoints, current)
	target_waypoint := slices.Index(waypoints, target)
	if target_waypoint > pos {
		return target_waypoint - pos
		// fmt.Printf("Robot travels %d positions from %s to %s\n", target_waypoint-pos, waypoints[pos], instruction)
	} else {
		return target_waypoint + (6 - pos)
		// fmt.Printf("Robot travels %d positions from %s to %s\n", pos+target_waypoint, waypoints[pos], instruction)
	}
}

func part1(robot_program []string) int {
	// Waypoints are a repeating pattern of roygbv
	// Robot starts at R
	// We need to find the total distance travelled by the robot_program
	// The program is just a list of the next waypoint to go to.
	// EG: Starting at r and instruction of o adds 1 because its the next waypoint, but r would add 6 since it has to go all the way back around
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	pos := 0
	output := 0

	for _, instruction := range robot_program {
		// Instruction holds the next waypoint we must visit

		output = output + find_distance(waypoints[pos], instruction)
		pos = slices.Index(waypoints, instruction)

	}

	return output
}

func part2(robot_program []string) int {
	// Same as part 1 but we need to re-arrange the program to go the furthest distance possible.
	// Starting at R you basically want to do all the Rs first then Vs then Bs and so on

	waypoints := []string{"r", "o", "y", "g", "b", "v"}

	// slices.SortFunc(robot_program, func(a, b string) int {
	// 	if a == b {
	// 		return 0
	// 	}
	// 	return slices.Index(waypoints, a) - slices.Index(waypoints, b)
	// })

	new_robot_program := []string{}

	pos := 0
	going := true
	for going {
		// Furthest possible element would be current WP, if there are none of those left then it would previous WP and so on
		count_current := count_strings(robot_program, waypoints[pos])
		if count_current > 0 {
			new_robot_program = append(new_robot_program, slices.Repeat([]string{waypoints[pos]}, count_current)...)
			// Remove all current from robot_program
			robot_program = slices.DeleteFunc(robot_program, func(instruction string) bool {
				return instruction == waypoints[pos]
			})
		} else {
			// Find out furthest possible letter that still exists in the program
			finding_furthest := true
			furthest_pos := pos
			for finding_furthest {
				furthest_pos = furthest_pos - 1
				if furthest_pos < 0 {
					furthest_pos = furthest_pos + 6
				}

				if count_strings(robot_program, waypoints[furthest_pos]) > 0 {
					// Furthest is now waypoints[furthest_pos]
					finding_furthest = false
				}
			}
			pos = furthest_pos
		}

		// fmt.Println(robot_program)
		if len(robot_program) == 0 {
			going = false
		}
	}

	return part1(new_robot_program)

}

func main() {
	// Load the data
	lines := utils.GetFileLines("input.txt")
	robot_program := strings.Split(lines[0], "")

	fmt.Printf("Part 1 - Total Distance Travelled: %d\n", part1(robot_program))
	fmt.Printf("Part 2 - Total Distance Travelled: %d\n", part2(robot_program))
}
