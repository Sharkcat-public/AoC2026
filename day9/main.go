package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	// create grid
	grid := make([][]string, 0)
	grid = append(grid, make([]string, 0))
	y := 1
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, make([]string, 0))
		grid[y] = append(grid[y], "#")
		for _, char := range line {
			grid[y] = append(grid[y], string(char))
		}
		grid[y] = append(grid[y], "#")
		y += 1
	}
	grid = append(grid, make([]string, 0))
	for i := 0; i < len(grid[1]); i++ {
		grid[0] = append(grid[0], "#")
		grid[y] = append(grid[y], "#")
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	add_until_possible(grid)
	fmt.Println(calculate_grid_cost(grid))
	// part 2

	simple_fill(grid)
	// print_grid(grid)
	expected_loop_length := (len(grid[0])*len(grid) - count_walls(grid))
	fmt.Printf("loop should be %d long, loop is %d long\n", expected_loop_length, count_loop_length(grid, 1, 1, 0, 1))
	fmt.Println(((len(grid[0]) * len(grid)) - count_walls(grid) - count_loop_length(grid, 1, 1, 0, 1)) == 0)
	fmt.Println(calculate_grid_cost(grid))
	// high 9028731791
}

func calculate_grid_cost(grid [][]string) int {
	sum := 0
	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[y])-1; x++ {
			// fmt.Printf("%s => %d * (%d + %d + %d) = %d\n", grid[y][x], char_cost(grid[y][x]), 1, x-1, (y-1)*1000, char_cost(grid[y][x])*(1+(x-1)+((y-1)*1000)))
			sum += char_cost(grid[y][x]) * (1 + ((x - 1) * 1000) + (y - 1))
		}
	}
	return sum
}

func char_cost(char string) int {
	switch char {
	case "|":
		return 2
	case "-":
		return 3
	case "F":
		return 5
	case "7":
		return 7
	case "L":
		return 11
	case "J":
		return 13
	default:
		return 0
	}
}

func print_grid(grid [][]string) {
	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[y])-1; x++ {
			fmt.Print(grid[y][x])
		}
		fmt.Println()
	}
	fmt.Println()
}

func copy_grid(grid [][]string) [][]string {
	new_grid := make([][]string, 0)
	for y := 0; y < len(grid); y++ {
		new_grid = append(new_grid, make([]string, 0))
		for x := 0; x < len(grid[y]); x++ {
			new_grid[y] = append(new_grid[y], grid[y][x])
		}
	}
	return new_grid
}

func simple_fill(grid [][]string) {
	x, y := find_empty_space(grid)
	for x >= 0 {
		choices := valid_choices(x, y, grid)
		if len(choices) > 0 {
			grid[y][x] = choices[0]
			add_until_possible(grid)
		}
		x, y = find_empty_space(grid)
	}
}

func fill01(grid [][]string) {
	expected_loop_length := (len(grid[0])*len(grid) - count_walls(grid))
	x, y := find_empty_space(grid)
	for x >= 0 {
		// fmt.Printf("%d %d surely this works :)\n", x, y)
		choices := valid_choices(x, y, grid)
		backup := copy_grid(grid)
		if len(choices) > 0 {
			// grid[y][x] = choices[0]
			// add_until_possible(grid)

			// max, max_i := 0, 0
			for _, ch := range choices {
				grid[y][x] = ch
				added_chars := add_until_possible_with_return(grid)
				valid := true
				for _, pos := range added_chars {
					switch grid[pos[1]][pos[0]] {
					case "-", "L", "F":
						tmp := count_loop_length(grid, pos[0], pos[1], 1, 0)
						switch tmp {
						case expected_loop_length:
							fmt.Printf("We won %d", calculate_grid_cost(grid))
							return
						case -1:
							valid = true
						default:
							valid = false
						}
					case "7":
						tmp := count_loop_length(grid, pos[0], pos[1], -1, 0)
						switch tmp {
						case expected_loop_length:
							fmt.Printf("We won %d", calculate_grid_cost(grid))
							return
						case -1:
							valid = true
						default:
							valid = false
						}
					default:
						tmp := count_loop_length(grid, pos[0], pos[1], 0, -1)
						switch tmp {
						case expected_loop_length:
							fmt.Printf("We won %d", calculate_grid_cost(grid))
							return
						case -1:
							valid = true
						default:
							valid = false
						}
					}
				}
				if valid {
					break
				}
				grid = copy_grid(backup)
				// 	if count_empty_spaces(grid) > max {
				// 		max_i = i
			}
			// 	grid = copy_grid(backup)
			// }
			// grid[y][x] = choices[max_i]
			// add_until_possible(grid)
		}
		x, y = find_empty_space_randomly(grid)
	}
}

func count_loop_length(grid [][]string, start_x int, start_y int, dx int, dy int) int {
	max_sum := len(grid) * len(grid[0])
	x, y := start_x+dx, start_y+dy
	sum := 1
	for !(x == start_x && y == start_y) {
		// fmt.Println(x, y)
		switch grid[y][x] {
		case "J":
			if dx == 1 {
				dx = 0
				dy = -1
			} else {
				dx = -1
				dy = 0
			}
		case "F":
			if dx == -1 {
				dx = 0
				dy = 1
			} else {
				dx = 1
				dy = 0
			}
		case "L":
			if dx == -1 {
				dx = 0
				dy = -1
			} else {
				dx = 1
				dy = 0
			}
		case "7":
			if dx == 1 {
				dx = 0
				dy = 1
			} else {
				dx = -1
				dy = 0
			}
		case ".":
			return -1
		case "#":
			return -2
		}
		sum += 1
		x += dx
		y += dy
		if sum > max_sum {
			return -3
		}
	}
	return sum
}

func count_walls(grid [][]string) int {
	sum := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] == "#" {
				sum += 1
			}
		}
	}
	return sum
}

func count_empty_spaces(grid [][]string) int {
	sum := 0
	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[y])-1; x++ {
			if grid[y][x] == "." {
				sum += 1
			}
		}
	}
	return sum
}

func find_empty_space_randomly(grid [][]string) (int, int) {
	all_empty := make([][2]int, 0)
	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[y])-1; x++ {
			if grid[y][x] == "." && len(valid_choices(x, y, grid)) > 0 {
				all_empty = append(all_empty, [2]int{x, y})
			}
		}
	}
	if len(all_empty) == 0 {
		return -1, -1
	}
	i := rand.Int() % len(all_empty)
	return all_empty[i][0], all_empty[i][1]
}

func find_empty_space(grid [][]string) (int, int) {
	for y := 1; y < len(grid)-1; y++ {
		for x := 1; x < len(grid[y])-1; x++ {
			if grid[y][x] == "." && len(valid_choices(x, y, grid)) > 0 {
				return x, y
			}
		}
	}
	return -1, -1
}

func add_until_possible(grid [][]string) {
	change := true
	for change {
		change = false
		for y := 1; y < len(grid)-1; y++ {
			for x := 1; x < len(grid[y])-1; x++ {
				change = add_only_choice(x, y, grid) || change
			}
		}
	}
}

func add_until_possible_with_return(grid [][]string) [][2]int {
	res := make([][2]int, 0)
	change := true
	for change {
		change = false
		for y := 1; y < len(grid)-1; y++ {
			for x := 1; x < len(grid[y])-1; x++ {
				change = add_only_choice(x, y, grid) || change
				if change {
					res = append(res, [2]int{x, y})
				}
			}
		}

	}
	return res
}

func add_only_choice(x int, y int, grid [][]string) bool {
	// not empty space
	if grid[y][x] != "." {
		return false
	}
	// exactly 2 routes out, must put there
	if is_route(-1, 0, grid[y][x-1])+is_route(1, 0, grid[y][x+1])+is_route(0, -1, grid[y-1][x])+is_route(0, 1, grid[y+1][x]) == 2 {
		if is_route(-1, 0, grid[y][x-1]) == 1 && is_route(1, 0, grid[y][x+1]) == 1 {
			grid[y][x] = "-"
			return true
		}
		if is_route(0, -1, grid[y-1][x]) == 1 && is_route(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "|"
			return true
		}
		if is_route(-1, 0, grid[y][x-1]) == 1 && is_route(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "7"
			return true
		}
		if is_route(1, 0, grid[y][x+1]) == 1 && is_route(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "F"
			return true
		}
		if is_route(0, -1, grid[y-1][x]) == 1 && is_route(1, 0, grid[y][x+1]) == 1 {
			grid[y][x] = "L"
			return true
		}
		if is_route(-1, 0, grid[y][x-1]) == 1 && is_route(0, -1, grid[y-1][x]) == 1 {
			grid[y][x] = "J"
			return true
		}
	}
	if is_blocked(-1, 0, grid[y][x-1])+is_blocked(1, 0, grid[y][x+1])+is_blocked(0, -1, grid[y-1][x])+is_blocked(0, 1, grid[y+1][x]) == 2 {
		if is_blocked(-1, 0, grid[y][x-1]) == 1 && is_blocked(1, 0, grid[y][x+1]) == 1 {
			grid[y][x] = "|"
			return true
		}
		if is_blocked(0, -1, grid[y-1][x]) == 1 && is_blocked(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "-"
			return true
		}
		if is_blocked(-1, 0, grid[y][x-1]) == 1 && is_blocked(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "L"
			return true
		}
		if is_blocked(1, 0, grid[y][x+1]) == 1 && is_blocked(0, 1, grid[y+1][x]) == 1 {
			grid[y][x] = "J"
			return true
		}
		if is_blocked(0, -1, grid[y-1][x]) == 1 && is_blocked(1, 0, grid[y][x+1]) == 1 {
			grid[y][x] = "7"
			return true
		}
		if is_blocked(-1, 0, grid[y][x-1]) == 1 && is_blocked(0, -1, grid[y-1][x]) == 1 {
			grid[y][x] = "F"
			return true
		}
	}
	return false
}

func valid_choices(x int, y int, grid [][]string) []string {
	res := make([]string, 0)
	if grid[y][x] != "." {
		return res
	}
	if is_route(-1, 0, grid[y][x-1])+is_route(1, 0, grid[y][x+1])+is_route(0, -1, grid[y-1][x])+is_route(0, 1, grid[y+1][x]) == 1 {
		if is_route(-1, 0, grid[y][x-1]) == 1 {
			res = append(res, "-")
			res = append(res, "7")
			res = append(res, "J")
			return res
		}
		if is_route(1, 0, grid[y][x+1]) == 1 {
			res = append(res, "-")
			res = append(res, "L")
			res = append(res, "F")
			return res
		}
		if is_route(0, -1, grid[y-1][x]) == 1 {
			res = append(res, "|")
			res = append(res, "L")
			res = append(res, "J")
			return res
		}
		if is_route(0, 1, grid[y+1][x]) == 1 {
			res = append(res, "|")
			res = append(res, "F")
			res = append(res, "7")
			return res
		}
	}
	if is_blocked(-1, 0, grid[y][x-1])+is_blocked(1, 0, grid[y][x+1])+is_blocked(0, -1, grid[y-1][x])+is_blocked(0, 1, grid[y+1][x]) == 1 {
		if is_blocked(-1, 0, grid[y][x-1]) == 1 {
			res = append(res, "|")
			res = append(res, "L")
			res = append(res, "F")
			return res
		}
		if is_blocked(1, 0, grid[y][x+1]) == 1 {
			res = append(res, "|")
			res = append(res, "J")
			res = append(res, "7")
			return res
		}
		if is_blocked(0, -1, grid[y-1][x]) == 1 {
			res = append(res, "-")
			res = append(res, "7")
			res = append(res, "F")
			return res
		}
		if is_blocked(0, 1, grid[y+1][x]) == 1 {
			res = append(res, "|")
			res = append(res, "J")
			res = append(res, "L")
			return res
		}
	}
	return res
}

func is_route(dx int, dy int, char string) int {
	if (dx == -1 && dy == 0) && (char == "-" || char == "F" || char == "L") {
		return 1
	}
	if (dx == 1 && dy == 0) && (char == "-" || char == "7" || char == "J") {
		return 1
	}
	if (dx == 0 && dy == -1) && (char == "|" || char == "F" || char == "7") {
		return 1
	}
	if (dx == 0 && dy == 1) && (char == "|" || char == "J" || char == "L") {
		return 1
	}
	return 0
}

func is_blocked(dx int, dy int, char string) int {
	if (dx == -1 && dy == 0) && !(char == "-" || char == "F" || char == "L" || char == ".") {
		return 1
	}
	if (dx == 1 && dy == 0) && !(char == "-" || char == "7" || char == "J" || char == ".") {
		return 1
	}
	if (dx == 0 && dy == -1) && !(char == "|" || char == "F" || char == "7" || char == ".") {
		return 1
	}
	if (dx == 0 && dy == 1) && !(char == "|" || char == "J" || char == "L" || char == ".") {
		return 1
	}
	return 0
}
