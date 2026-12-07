package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type location struct {
	id         string
	x          int
	y          int
	known      bool
	input_type int // 0 we have coords, 1 delta from point, 2 between two points, 3 is A - B
	delta_x    int
	delta_y    int
	loc_a      string // used for delta
	loc_b      string
}

// returns 1/0 if loc was found, and then x and y coords
func get_loc(loc string, locs map[string][]location, visited []string) [3]int {
	if slices.Contains(visited, loc) {
		// fmt.Printf("Already visited %s\n", loc)
		return [3]int{0, 0, 0}
	}
	visited = append(visited, loc)
	// fmt.Println(visited)
	// fmt.Printf("searching for %s\n", loc)
	// fmt.Println(locs[loc])

	for _, l := range locs[loc] {
		if l.known {
			return [3]int{1, l.x, l.y}
		}
		if l.input_type == 1 {
			delta := get_loc(l.loc_a, locs, visited)
			if delta[0] == 1 {
				l.x = l.delta_x + delta[1]
				l.y = l.delta_y + delta[2]
				l.known = true
				return [3]int{1, l.x, l.y}
			}
		}
		if l.input_type == 2 {
			a := get_loc(l.loc_a, locs, visited)
			b := get_loc(l.loc_b, locs, visited)
			if a[0] == 1 && b[0] == 1 {
				l.x = (a[1] + b[1]) / 2
				l.y = (a[2] + b[2]) / 2
				l.known = true
				return [3]int{1, l.x, l.y}
			}
		}
		if l.input_type == 3 {
			a := get_loc(l.loc_a, locs, visited)
			b := get_loc(l.loc_b, locs, visited)
			if a[0] == 1 && b[0] == 1 {
				l.x = (a[1] - b[1])
				l.y = (a[2] - b[2])
				l.known = true
				return [3]int{1, l.x, l.y}
			}
		}

	}
	// fmt.Printf("Unknown loc %s\n", loc)
	return [3]int{0, 0, 0}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	reg_loc := regexp.MustCompile(`(.+) is at (\d+),(\d+)`)
	reg_between := regexp.MustCompile(`(.+) is between (.+) and (.+)`)
	reg_from := regexp.MustCompile(`(.+) is ([+,-]\d+),([+,-]\d+) from (.+)`)
	locs := make(map[string][]location)
	for scanner.Scan() {
		line := scanner.Text()
		// A is at 10606,13707
		if reg_loc.FindString(line) != "" {
			matches := reg_loc.FindAllStringSubmatch(line, 1)
			x, _ := strconv.Atoi(matches[0][2])
			y, _ := strconv.Atoi(matches[0][3])
			l, ok := locs[matches[0][1]]
			if ok {
				l = append(l, location{id: matches[0][1], x: x, y: y, known: true})
				locs[matches[0][1]] = l
			} else {
				locs[matches[0][1]] = []location{{id: matches[0][1], x: x, y: y, known: true}}
			}
			// fmt.Println(locs[matches[0][1]])
		}
		// X is between A and B
		if reg_between.FindString(line) != "" {
			matches := reg_between.FindAllStringSubmatch(line, 1)
			l, ok := locs[matches[0][1]]
			if ok {
				l = append(l, location{id: matches[0][1], known: false, input_type: 2, loc_a: matches[0][2], loc_b: matches[0][3]})
				locs[matches[0][1]] = l
			} else {
				locs[matches[0][1]] = []location{{id: matches[0][1], known: false, input_type: 2, loc_a: matches[0][2], loc_b: matches[0][3]}}
			}

			// x is between a and b => a is x - b && b is x - a
			l, ok = locs[matches[0][2]]
			if ok {
				l = append(l, location{id: matches[0][2], known: false, input_type: 3, loc_a: matches[0][1], loc_b: matches[0][3]})
				locs[matches[0][2]] = l
			} else {
				locs[matches[0][2]] = []location{{id: matches[0][2], known: false, input_type: 3, loc_a: matches[0][1], loc_b: matches[0][3]}}
			}

			l, ok = locs[matches[0][3]]
			if ok {
				l = append(l, location{id: matches[0][3], known: false, input_type: 3, loc_a: matches[0][1], loc_b: matches[0][2]})
				locs[matches[0][3]] = l
			} else {
				locs[matches[0][3]] = []location{{id: matches[0][3], known: false, input_type: 3, loc_a: matches[0][1], loc_b: matches[0][2]}}
			}
			// fmt.Println(locs[matches[0][1]])
		}
		// B is +17,-161 from A
		if reg_from.FindString(line) != "" {
			matches := reg_from.FindAllStringSubmatch(line, 1)
			delta_x, _ := strconv.Atoi(matches[0][2])
			delta_y, _ := strconv.Atoi(matches[0][3])
			l, ok := locs[matches[0][1]]
			if ok {
				l = append(l, location{id: matches[0][1], known: false, input_type: 1, delta_x: delta_x, delta_y: delta_y, loc_a: matches[0][4]})
				locs[matches[0][1]] = l
			} else {
				locs[matches[0][1]] = []location{{id: matches[0][1], known: false, input_type: 1, delta_x: delta_x, delta_y: delta_y, loc_a: matches[0][4]}}
			}

			l, ok = locs[matches[0][4]]
			if ok {
				l = append(l, location{id: matches[0][4], known: false, input_type: 1, delta_x: -delta_x, delta_y: -delta_y, loc_a: matches[0][1]})
				locs[matches[0][4]] = l
			} else {
				locs[matches[0][4]] = []location{{id: matches[0][4], known: false, input_type: 1, delta_x: -delta_x, delta_y: -delta_y, loc_a: matches[0][1]}}
			}
			// fmt.Println(locs[matches[0][1]])
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	visited := make([]string, 0)
	fmt.Println(get_loc("X", locs, visited))

}
