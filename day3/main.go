package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type coord struct {
	x int
	y int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	coords := make([]coord, 0)
	var y = 0
	for scanner.Scan() {
		line := scanner.Text()
		for x, char := range line {
			if string(char) == "#" {
				coords = append(coords, coord{x, y})
			}
		}
		y += 1
	}
	// fmt.Println(coords)

	reg_sum := get_normal_squares(coords)
	fmt.Println(reg_sum)
	sum := get_all_squares(coords) //- reg_sum
	fmt.Println(sum)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
func get_normal_squares(coords []coord) int {
	sum := 0
	for _, fst := range coords {
		for _, sec := range coords {
			if sec.x > fst.x && sec.y > fst.y && sec.x-fst.x == sec.y-fst.y {
				left := false
				right := false
				for _, corn := range coords {
					if corn.x == sec.x && corn.y == fst.y {
						left = true
					}
					if corn.x == fst.x && corn.y == sec.y {
						right = true
					}
				}
				if left && right {
					sum += 1
				}

			}
		}
	}
	return sum
}

// and we're getting regular squares twice wahoo; nevermind thank you ta trix
func get_all_squares(coords []coord) int {
	sum := 0
	for _, fst := range coords {
		for _, sec := range coords {
			if sec.x >= fst.x && sec.y > fst.y && !(fst.x == sec.x && fst.y == sec.y) {
				// fmt.Printf("%d %d\n", fst, sec)
				third := false
				fourth := false
				for _, corn := range coords {
					if sec.x-corn.x == sec.y-fst.y && corn.y-sec.y == sec.x-fst.x {
						// fmt.Printf("third %d\n", corn)
						third = true
					}
					if fst.x-corn.x == sec.y-fst.y && corn.y-fst.y == sec.x-fst.x {
						// fmt.Printf("fourth %d\n", corn)
						fourth = true
					}
				}
				if third && fourth {
					sum += 1
					// fmt.Println()
				}
			}
		}
	}
	return sum
}
