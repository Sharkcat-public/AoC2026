package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

type location struct {
	id         string
	x          int
	y          int
	known      bool
	input_type int // 0 we have coords, 1 delta from point, 2 between two points
	delta_x    int
	delta_y    int
	loc_a      string // used for delta
	loc_b      string
}

// returns 1/0 if loc was found, and then x and y coords
func get_loc(loc string, locs map[string]location) [3]int {
	fmt.Printf("searching for %s\n", loc)
	if locs[loc].known {
		return [3]int{1, locs[loc].x, locs[loc].y}
	}
	if locs[loc].input_type == 1 {
		delta := get_loc(locs[loc].loc_a, locs)
		l, ok := locs[loc]
		if ok {
			l.x = locs[loc].delta_x + delta[0]
			l.y = locs[loc].delta_y + delta[1]
			l.known = true
			locs[loc] = l
		}
		return [3]int{1, locs[loc].x, locs[loc].y}
	}
	if locs[loc].input_type == 2 {
		a := get_loc(locs[loc].loc_a, locs)
		b := get_loc(locs[loc].loc_b, locs)
		l, ok := locs[loc]
		if ok {
			l.x = (a[0] + b[0]) / 2
			l.y = (a[1] + b[1]) / 2
			l.known = true
			locs[loc] = l
		}
		return [3]int{1, locs[loc].x, locs[loc].y}
	}
	fmt.Printf("Unknown loc %s\n", loc)
	return [3]int{0, 0, 0}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	reg_loc := regexp.MustCompile(`(.+) is at (\d+),(\d+)`)
	reg_between := regexp.MustCompile(`(.+) is between (.+) and (.+)`)
	reg_from := regexp.MustCompile(`(.+) is ([+,-]\d+),([+,-]\d+) from (.+)`)
	locs := make(map[string]location)
	for scanner.Scan() {
		line := scanner.Text()
		if reg_loc.FindString(line) != "" {
			matches := reg_loc.FindAllStringSubmatch(line, 1)
			x, _ := strconv.Atoi(matches[0][2])
			y, _ := strconv.Atoi(matches[0][3])
			locs[matches[0][1]] = location{id: matches[0][1], x: x, y: y, known: true}
			// fmt.Println(locs[matches[0][1]])
		}
		if reg_between.FindString(line) != "" {
			matches := reg_between.FindAllStringSubmatch(line, 1)
			locs[matches[0][1]] = location{id: matches[0][1], known: false, input_type: 2, loc_a: matches[0][2], loc_b: matches[0][3]}
			// fmt.Println(locs[matches[0][1]])
		}
		if reg_from.FindString(line) != "" {
			matches := reg_from.FindAllStringSubmatch(line, 1)
			delta_x, _ := strconv.Atoi(matches[0][2])
			delta_y, _ := strconv.Atoi(matches[0][3])
			locs[matches[0][1]] = location{id: matches[0][1], known: false, input_type: 1, delta_x: delta_x, delta_y: delta_y, loc_a: matches[0][4]}
			// fmt.Println(locs[matches[0][1]])
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(get_loc("PVKRKB", locs))

}
