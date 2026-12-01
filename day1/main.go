// hmm dictionary and count up? one pass through list
// yeah thats the first thought
// i'm opening go docs, i don't know any syntax xdd

// ah fuck how to stdin redirect in powershell
// for line by line?
// isn't it better to read file somehow? idk how to pipe in powe
// yeah read file as list of lines
// can do it as a buffer hold on
// yeah buffer works probably
// we can read commnad line arguments for the script, idk how difficult it is in go tho
// ach i wanted to dodge putting filenames in here but idk how to do stdin anymore
// okay nice

// figured it out wahoo Get-Content -Path sample.txt | go run main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

var m map[int]int

func main() {
	m = make(map[int]int)
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := scanner.Text()
		//fmt.Println(line)
		// schaise have to typecast and its annoying
		num, err := strconv.Atoi(line)
		fmt.Println(num)
		// FML it was err != nil
		// what was missing? xdd oooooooh
		if err == nil {
			m[num]++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("error")
	}

	// now sort and grab first 3 i guess?
	// yeah, i'm looking into how to sort dict... uuuh map
	// oh wait... what i'm writing should iterate over the keys* and return sorted list of keys, idk if there is simpler solution tho
	// what i'm finding is just making an array and inserting in sorted order
	// try that under my solution :)) we'll see what works
	fmt.Println("solution:")
	keys := make([]int, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	// makes sense that there is some sort function
	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})

	// its sorting the keys not the values hmmm
	// the link is lying it says sort by key or value but it only does keys bruh
	// try running now with that function SliceStable hmmm ooh
	// it worked
	// ah yes
	// wahoo
	solution := 1
	for i := 0; i < 3; i++ {
		//fmt.Println("%d %d", k, m[k])
		fmt.Println(keys[i], m[keys[i]])
		solution *= keys[i]
	}
	fmt.Println("solution part 1:", solution)
	// time to run the real input
	// i think its good manners to not push inputs to git right? the creator doesn't like it i think
	// idc, but we can put them in gitignore
	// i don't see a problem if the input is not like 1mb+
	// oooh okay, yeah... yeah i found it in q&a
	// what, it's saying i got wrong answer xdd
	// 108962172 oooh everyone has different input? whar
	// yes sometimes you get dumb edge cases others dont as well
	// yippieeeeee 1 gold star
	// i can't run anything in your terminal 236505828
	// yaaay got it

	// part 2 pretty free though can just reverse and do it again
	// yeah just get last 3 elements from the result
	// xdd i would've done i:= len(keys); > len(keys)-3;i--
	// thats way too smart for me i can only go up; fair
	solution2 := 1
	for i := len(keys) - 3; i < len(keys); i++ {
		solution2 *= keys[i]
		fmt.Println(keys[i], m[keys[i]])
	}
	fmt.Println("solution part 2:", solution2)
}

// kacke
// LO there is nothing
// GG
// Curiously, it's the right answer for someone else; you might be logged in to the wrong account or just unlucky.
// i forgor about the inputs already
// ooooh lol GG
// LO i'm first... well ahead of you
// nobody cares about readablity of code anyways
