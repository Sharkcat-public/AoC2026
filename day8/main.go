package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	seed := strings.Split(scanner.Text(), " ")[1]
	scanner.Scan()
	start, _ := strconv.Atoi(strings.Split(scanner.Text(), " ")[2])
	scanner.Scan()
	length, _ := strconv.Atoi(strings.Split(scanner.Text(), " ")[2])

	fmt.Printf("%s %d %d\n", seed, start, length)
	text := strings.Builder{}
	text.WriteString(seed)
	pos := 0
	curr_len := 1
	for text.Len() < start+length {
		curr_text := text.String()
		for i := 0; i < curr_len; i++ {
			text.WriteByte(curr_text[pos+curr_len-1-i])
		}
		pos += 1
		curr_len += 1

	}
	// fmt.Println(text.String())
	fmt.Println(text.String()[start-1 : start+length-1])
	fmt.Println()

	start += 100000000000000

	for i := range length {
		pos := start + i
		for pos > len(seed) {
			pos -= len(seed)
			j := 1
			sum := 0
			for sum < pos {
				sum += j
				j += 1
			}
			step := j - 1
			lett := pos - sum + j - 1
			pos = 2*step - lett
		}
		fmt.Print(string(seed[pos-1]))
	}
	fmt.Println()
}
