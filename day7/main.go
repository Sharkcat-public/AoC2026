package main

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"maps"
	"math/rand"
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
		return [3]int{0, 0, 0}
	}
	visited = append(visited, loc)
	// fmt.Println(visited)
	// fmt.Printf("searching for %s\n", loc)
	// fmt.Println(locs[loc])

	exact_loc := location{id: loc, x: 0, y: 0, known: false}
	for _, l := range locs[loc] {
		if l.known {
			exact_loc.x = l.x
			exact_loc.y = l.y
			exact_loc.known = true
			// fmt.Printf("%s is at %d,%d\n", l.id, l.x, l.y)
		}
	}
	if exact_loc.known {
		locs[loc] = []location{exact_loc}
	}

	if len(locs[loc]) > 1 {
		fst := locs[loc][0]
		locs[loc] = locs[loc][1:]
		locs[loc] = append(locs[loc], fst)
	}

	for len(locs[loc]) > 0 {
		l := locs[loc][0]
		i := 0
		// for i, l := range locs[loc] {
		if l.known {
			// fmt.Printf("%s is at %d,%d\n", l.id, l.x, l.y)
			return [3]int{1, l.x, l.y}
		}
		// fmt.Printf("searching for %s\n", loc)
		if l.input_type == 1 {
			delta := get_loc(l.loc_a, locs, visited)
			if delta[0] == 1 {
				l.x = l.delta_x + delta[1]
				l.y = l.delta_y + delta[2]
				l.known = true
				l.input_type = 0
				locs[loc][i] = l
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
				l.input_type = 0
				locs[loc][i] = l
				return [3]int{1, l.x, l.y}
			}
		}
		if l.input_type == 3 {
			a := get_loc(l.loc_a, locs, visited)
			b := get_loc(l.loc_b, locs, visited)
			if a[0] == 1 && b[0] == 1 {
				l.x = (2*a[1] - b[1])
				l.y = (2*a[2] - b[2])
				l.known = true
				l.input_type = 0
				locs[loc][i] = l
				return [3]int{1, l.x, l.y}
			}
		}
		if !locs[loc][0].known {
			locs[loc] = locs[loc][1:]
		}
	}
	// fmt.Printf("Unknown loc %s\n", loc)
	return [3]int{0, 0, 0}
}

// this should in theory do something, but it doesn't :))
func shenans(locs map[string][]location) {
	for _, ll := range locs {
		x := 0
		y := 0
		// fst := ""
		known := false
		for _, l := range ll {
			if l.known {
				x = l.x
				y = l.y
				// fst = l.id
				known = true
			}
		}
		if known {
			for _, l := range ll {
				if l.input_type == 2 {
					// fmt.Printf("%s %s\n", fst, l.id)
					// fmt.Println(l)
					a := l.loc_a
					b := l.loc_b
					for _, k := range locs[a] {
						// fmt.Println(k)
						if k.input_type == 1 && k.loc_a == b {
							fmt.Println("wahoo")
							locs[a] = append(locs[a], location{id: a, x: (x - k.delta_x) / 2, y: (y - k.delta_y) / 2, known: true})
						}
					}
					for _, k := range locs[b] {
						if k.input_type == 1 && k.loc_a == a {
							fmt.Println("wahoo")
							locs[b] = append(locs[b], location{id: b, x: (x - k.delta_x) / 2, y: (y - k.delta_y) / 2, known: true})
						}
					}
				}
				if l.input_type == 3 {
					a := l.id
					b := l.loc_a
					for _, k := range locs[a] {
						if k.input_type == 1 && k.loc_a == b {
							fmt.Println("wahoo")
							locs[a] = append(locs[a], location{id: a, x: (2*x - k.delta_x) / 2, y: (2*y - k.delta_y) / 2, known: true})
						}
					}
					for _, k := range locs[b] {
						if k.input_type == 1 && k.loc_a == a {
							fmt.Println("wahoo")
							locs[b] = append(locs[b], location{id: b, x: (2*x - k.delta_x) / 2, y: (2*y - k.delta_y) / 2, known: true})
						}
					}
				}
			}
		}

	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	reg_loc := regexp.MustCompile(`(.+) is at ([+,-]*\d+),([+,-]*\d+)`)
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

			// x is between a and b => a is 2x - b && b is 2x - a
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
	fmt.Println(len(locs))
	shenans(locs)

	keys := slices.Collect(maps.Keys(locs))

	c := 0
	for _, l := range locs {
		for _, ll := range l {
			if ll.known {
				c += 1
				// fmt.Printf("%s %d %d\n", ll.id, ll.x, ll.y)
				break
			}
		}
	}
	fmt.Println(c)

	fmt.Println(get_loc(keys[rand.Int()%len(keys)], locs, visited))

	img := image.NewRGBA(image.Rectangle{image.Point{0, 0}, image.Point{16000, 16000}})
	c = 0
	for _, l := range locs {
		for _, ll := range l {
			if ll.known {
				c += 1
				fmt.Printf("%s is at %d,%d\n", ll.id, ll.x, ll.y)
				draw.Draw(img, image.Rect(ll.x+550, ll.y+550, ll.x+450, ll.y+450), &image.Uniform{color.RGBA{uint8(rand.Int()) % 255, uint8(rand.Int()) % 255, uint8(rand.Int()) % 255, 255}}, image.ZP, draw.Src)
				break
			}
			// fmt.Println(ll)
		}
	}
	fmt.Println(c)
	f, _ := os.Create("image.png")

	png.Encode(f, img)
	// -5000 and 8000*8000
}
