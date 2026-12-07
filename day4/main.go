package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type mystr string

func (a mystr) replace_char(index int, c string) mystr {
	return mystr(string(a[:index]) + c + string(a[index+1:]))
}

func (text mystr) compare_with_replace(candidate mystr) mystr {
	adjust := 0
	for i := 0; i < len(text); i++ {
		if i-adjust == len(candidate) {
			adjust += len(candidate)
		}
		if string(text[i]) == "?" && !(string(candidate[i-adjust]) == "?") {

		} else if !(string(text[i]) == "?") && string(candidate[i-adjust]) == "?" {
			candidate = candidate.replace_char(i-adjust, string(text[i]))
		} else if !(text[i] == candidate[i-adjust]) {
			return ""
		}
	}
	return candidate
}

func main() {
	sum := 0
	scanner := bufio.NewScanner(os.Stdin)
	whole_text := ""
	for scanner.Scan() {
		line := mystr(scanner.Text())
		whole_text += string(line)
		candidate := mystr("")
		length := 1
		for len(candidate) == 0 {
			for i := 0; i < length; i++ {
				candidate = mystr(string(candidate) + "?")
			}
			candidate = line.compare_with_replace(candidate)
			length += 1
		}
		sum += len(candidate)
	}
	fmt.Println(sum)

	candidate := mystr("")
	length := 1
	for len(candidate) == 0 {
		for i := 0; i < length; i++ {
			candidate = mystr(string(candidate) + "?")
		}
		candidate = mystr(whole_text).compare_with_replace(candidate)
		length += 1
	}
	fmt.Println(len(candidate))

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
