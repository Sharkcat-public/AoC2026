package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type light struct {
	id        int
	neighbors []int
}

func add_light(lights map[int]light, a int, b int) {
	l, ok := lights[a]
	if ok {
		if !slices.Contains(l.neighbors, b) {
			l.neighbors = append(l.neighbors, b)
			lights[a] = l
		}
	} else {
		arr := make([]int, 0)
		arr = append(arr, b)
		lights[a] = light{a, arr}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lights := make(map[int]light)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "-")
		num, _ := strconv.Atoi(parts[0])
		for i := range strings.SplitSeq(parts[1], ",") {
			neigh, _ := strconv.Atoi(i)
			add_light(lights, num, neigh)
			add_light(lights, neigh, num)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("error")
	}
	// fmt.Println(lights)

	size := int(math.Sqrt(float64(len(lights))))
	fmt.Println(size)

	grid := make([][]light, size)
	for i := range grid {
		grid[i] = make([]light, size)
	}
	first_row(grid, lights, size)
	for i := 1; i < size-1; i++ {
		middle_row(grid, lights, size, i)
	}
	last_row(grid, lights, size)
	fmt.Println("If you see empty elements, some fuckery happened. Rerun until it fixes itself, if it doesn't good luck finding the bug :)")
	fmt.Println(grid[size-1])
	fmt.Print("Part 1 solution: ")
	fmt.Println(grid[size/2][size/2])

	fmt.Print("Good luck calculating part 2 solution from this :)\n")
	for x := 0; x < size; x++ {
		for y := 0; y < size; y++ {
			if grid[x][y].id == 1 {
				fmt.Printf("1: %d %d\n", y, x)
			}
			if grid[x][y].id == 2 {
				fmt.Printf("2: %d %d\n", y, x)
			}
			if grid[x][y].id == 3 {
				fmt.Printf("3: %d %d\n", y, x)
			}
			if grid[x][y].id == 2026 {
				fmt.Printf("2026: %d %d\n", y, x)
			}
		}
	}

}

func first_row(grid [][]light, lights map[int]light, size int) {
	first := -1
	for _, fst := range lights {
		if len(fst.neighbors) == 2 {
			first = fst.id
		}
	}
	grid[0][0] = lights[first]
	delete(lights, first)

	for i := 1; i < size; i++ {
		next := -1
		for _, l := range lights {
			if len(l.neighbors) == 3 && slices.Contains(l.neighbors, grid[0][i-1].id) {
				next = l.id
			}
		}
		grid[0][i] = lights[next]
		delete(lights, next)
	}

	next := -1
	for _, l := range lights {
		if len(l.neighbors) == 2 && slices.Contains(l.neighbors, grid[0][size-2].id) {
			next = l.id
		}
	}
	grid[0][size-1] = lights[next]
	delete(lights, next)
}

func middle_row(grid [][]light, lights map[int]light, size int, row int) {
	first := -1
	for _, fst := range lights {
		if len(fst.neighbors) == 3 && slices.Contains(fst.neighbors, grid[row-1][0].id) {
			first = fst.id
		}
	}
	grid[row][0] = lights[first]
	delete(lights, first)

	for i := 1; i < size; i++ {
		next := -1
		for _, l := range lights {
			if len(l.neighbors) == 4 && slices.Contains(l.neighbors, grid[row][i-1].id) && slices.Contains(l.neighbors, grid[row-1][i].id) {
				next = l.id
			}
		}
		grid[row][i] = lights[next]
		delete(lights, next)
	}

	next := -1
	for _, l := range lights {
		if len(l.neighbors) == 3 && slices.Contains(l.neighbors, grid[row][size-2].id) {
			next = l.id
		}
	}
	grid[row][size-1] = lights[next]
	delete(lights, next)
}

func last_row(grid [][]light, lights map[int]light, size int) {
	first := -1
	for _, fst := range lights {
		if len(fst.neighbors) == 2 {
			first = fst.id
		}
	}
	grid[size-1][0] = lights[first]
	delete(lights, first)

	for i := 1; i < size; i++ {
		next := -1
		for _, l := range lights {
			if len(l.neighbors) == 3 && slices.Contains(l.neighbors, grid[size-1][i-1].id) && slices.Contains(l.neighbors, grid[size-2][i].id) {
				next = l.id
			}
		}
		grid[size-1][i] = lights[next]
		delete(lights, next)
	}

	next := -1
	for _, l := range lights {
		if len(l.neighbors) == 2 && slices.Contains(l.neighbors, grid[size-1][size-2].id) {
			next = l.id
		}
	}
	grid[size-1][size-1] = lights[next]
	delete(lights, next)
}
