package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

// hmm i don't see the input files in shared workspace
// i tried to create my input and it's saying that it already exists probably gitignored or idk
// input is not that long i'll copy it here, so move it to txt
// yeah i created an empty file for you but i guess you dont see it

func main() {
	m := make(map[string]map[string]int)
	// aaaaaa
	r := map[string]int{
		"r": 6,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	m["r"] = r

	o := map[string]int{
		"o": 6,
		"y": 1,
		"g": 2,
		"b": 3,
		"v": 4,
		"r": 5,
	}
	m["o"] = o
	// what is even happening here xdd, i think i understand, but i'm curious
	y := map[string]int{
		"y": 6,
		"g": 1,
		"b": 2,
		"v": 3,
		"r": 4,
		"o": 5,
	}
	m["y"] = y
	// dont judge
	// can you run the code, when valid?
	// ty
	g := map[string]int{
		"g": 6,
		"b": 1,
		"v": 2,
		"r": 3,
		"o": 4,
		"y": 5,
	}
	m["g"] = g
	b := map[string]int{
		"b": 6,
		"v": 1,
		"r": 2,
		"o": 3,
		"y": 4,
		"g": 5,
	}
	m["b"] = b

	v := map[string]int{
		"v": 6,
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
	}
	m["v"] = v

	sorter := map[string]int{
		"r": 0,
		"o": 5,
		"y": 4,
		"g": 3,
		"b": 2,
		"v": 1,
	}

	scanner := bufio.NewScanner(os.Stdin)
	// i'm ready to run my code, but i don't even see shared terminal
	// im struggling here gimme a sec xdd
	// yeah sure, just run it when you're ready and i want to see results
	// do you see it?
	// yes i need to figure out why there are 5 outputs xdd and negative xdd
	// 0 is from me
	// input are multiple lines? 3 lines? okay got it, you can continue i'll debug mine
	// yeah its all 3 sample lines
	// oh okay
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("Sharkie result part 1:", mod_save_me(line))
		fmt.Println("Tatrix result part 1:", beepboop(line, m))
		fmt.Println("Sharkie sort dings part 2:", convoluted_sort(line))
		fmt.Println("Sharkie part 2:", mod_save_me(convoluted_sort(line)))
		fmt.Println("Tatrix sort dings part 2:", boopbeep(line, sorter))
		fmt.Println("Tatrix part 2:", beepboop(boopbeep(line, sorter), m))
	}
	// beepboop boopbeep, not boopbeep beepboop xdd
	// wahoo
	// that's my input? or is it yours? wahoo
	// GG, yeah you also helped with array init
	// its mine and its correct yippee thank you for helping gg its something
	// thevoices
	if err := scanner.Err(); err != nil {
		fmt.Println("error")
	}
}

// i'll try my modulo math, you can work on your 2d map if you want yep
// yeah can just call our own funcs from the scanner for all 3 samples
// oh yeah it takes whole line, okay
func mod_save_me(line string) int {
	// surely there is easier way how to map this but whatever
	// it sure is less cursed than me doing it 6 times; LO yes
	char_to_num := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	// ))
	sum := 0
	current_pos := 0
	for _, char := range line {
		// apparenly golang modulo and python modulo have different behavior for negative numbers, so i need to do this weird operation %+%
		move := ((char_to_num[string(char)]-current_pos)%6 + 6) % 6
		if move == 0 {
			move = 6
		}
		sum += move
		current_pos = ((current_pos+move)%6 + 6) % 6
		// fmt.Printf("move %d pos %d ", move, current_pos)
	}
	// fmt.Println()
	return sum
}

func convoluted_sort(line string) string {
	char_to_num := map[string]int{
		"r": 0,
		"o": 5,
		"y": 4,
		"g": 3,
		"b": 2,
		"v": 1,
	}
	num_to_char := map[int]string{
		0: "r",
		5: "o",
		4: "y",
		3: "g",
		2: "b",
		1: "v",
	}
	// i think it resizes on its own here now its initialized
	// it's showing that it's slice of nil values.. oh you fixed it, ty
	// xdd
	uuuh := make([]int, len(line))
	for i, char := range line {
		uuuh[i] = char_to_num[string(char)]
	}
	slices.Sort(uuuh)
	var output = ""
	for _, num := range uuuh {
		output += num_to_char[num]
	}
	return output

}

// i'll try to make code valid
// i'll grab a drink but would be ready to try yeah mine still does nothing reallymad
// NothingHappened
// wahoo; maths :))
// mods why is yours working and mine scuffed
// surely your approach will help us with 2nd part catSmile; yep got it correct , ty; sure sure, i'll try to read yours and understand how it works
// here it is with your input
// gimme a sec to think about why mine is dumb oooooooooooh im tupid or am i
// uuh are you counting if going from same letter to same letter as 6? or 0? should be 6; yep that should fix it :)) almost xdd; the worst problem
// is the first slice correct? the pos character.. wait aren't you doing first char to first char in first loop? wait that just skips the first char now, yeah... uuh
// pos should be 0 at the beginning, cause you're always starting from red; oh yep, that explains the struggle; wahoo
// reading part 2; oh it's not giga difficult, but coming up with easy math won't be easy xdd
// i think i can do just one easy math equation, yes.,.. oh yeah we can do a custom sort..
// but i'm pretty sure there is also easy equation like 6*(len(line))-something when moving from one letter to another (+ if there is missing letter it's -2)
// uuuh that might be just it xdd 6*(len)-amount_of_different_letters... not really because if it's just ro then it's 6+1 because r->o is 1 so maybe like missing letters?

// -1*(amount of different letters) for the moves?
// oh WHY AM I OFF BY 1 NOW
// i'm doing something stupid on the first one i think but yeeeeeeeek
// oh its always start at red not start at first one of the instruction........... dumbass
// yeah exactly the first one is being counted
// wahoo

// ach du kacke my first idea is the most primitive option
// isn't it essentially just sorting the route and running it through the OG func
func beepboop(line string, mappie map[string]map[string]int) int {
	distance := 0
	pos := "r"

	for _, char := range line {
		distance += mappie[pos][string(char)]
		pos = string(char)
	}
	return distance
}

// 1 might fail on some typing shit nevermind :))) i just make string into array of ints and sorted that.. and then back to string xdd
// but looking at results, they are not correct, so i'm going back to my func
// ok fair enough i think in spirit i tried the same thing copium
// iask, can you put new example inputs from part 2 into our stuff, oh there is a lot of going on... i didn't scroll
// can you run 1 test without your debug log? ty
// well i'm getting good results on part 2 samples, prayge it works on real data
// wahoo
// small hint, look at my ordering of the letters
// kinda,it's at least reordered; i'm also confused now, because sort is doing something, but  if it works i would expect it to give at least fully ordered array
// okay, maybe you need to have slice of runes, instead of slice of strings?
// yeah thats the problem i think
// i thought i am being smart by just using one of my dumbass maps
// my laundry is done so i asked gippity what the correct func to use is maybe it works with this
// at this point im half sure its just because it sorts in place and i dont properly access it to return idk never mind
// oha, yeah now it looks ordered; i uncommented my ordering so we can seeif  it's different
// that's just the stuff i showed, that order is kinda weird.. like 054321
// well its still wrong but at least it changed the order lmao
// its only the part 2 samples now if you can see it through all my spam sowwwwwyyy
// groovy yoyo mhm
// groovy mama groovy
// okay i'm still confident that there is math to be mathed, but i'm just going to sort the string as well xdd
// yeah i'm being dumb about the sorting anyways wtf am i comparing
// i miss python where a string is also just a slice reallymad
func boopbeep(line string, mappie map[string]int) string {
	lineslice := strings.Split(line, "")
	slices.SortFunc(lineslice, func(i, j string) int {
		return cmp.Compare(mappie[i], mappie[j])
	})
	return strings.Join(lineslice, "")
}
