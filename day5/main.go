package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func append_num_fun(num int) func(int) int {
	return func(value int) int {
		if num > 9 || num < 0 {
			log.Fatal("%d is not 1 digit", num)
		}
		if value == 0 {
			return num
		} else {
			return value*10 + num
		}
	}
}

func mult_by_num_fun(num int) func(int) int {
	return func(value int) int {
		return value * num
	}
}

func div_by_num_fun(num int) func(int) int {
	return func(value int) int {
		return value / num
	}
}

func replace_by_num_fun(num, sec_num int) func(int) int {
	return func(value int) int {
		str_value := strconv.Itoa(value)
		str_value = strings.ReplaceAll(str_value, strconv.Itoa(num), strconv.Itoa(sec_num))
		value, _ = strconv.Atoi(str_value)
		return value
	}
}

func oct_fun() func(int) int {
	return func(value int) int {
		value, _ = strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return value
	}
}

func bksp_fun() func(int) int {
	return func(value int) int {
		if value < 10 {
			return 0
		}
		str_value := strconv.Itoa(value)
		str_value = str_value[:len(str_value)-1]
		value, _ = strconv.Atoi(str_value)
		return value
	}
}

func nothing_fun() func(int) int {
	return func(value int) int {
		return value
	}
}

func main() {
	functions := make([]func(int) int, 0)
	// functions = append(functions, append_num_fun(4))
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		functions = append(functions, nothing_fun())
		operations := strings.Split(scanner.Text(), " ")
		for _, op := range operations {
			if len(op) == 3 {
				num, _ := strconv.Atoi(string(op[1]))
				functions = append(functions, append_num_fun(num))
			} else if string(op[1]) == "*" {
				num, _ := strconv.Atoi(string(op[2]))
				functions = append(functions, mult_by_num_fun(num))
			} else if string(op[1]) == "/" {
				num, _ := strconv.Atoi(string(op[2]))
				functions = append(functions, div_by_num_fun(num))
			} else if string(op[2]) == "-" {
				num, _ := strconv.Atoi(string(op[1]))
				sec_num, _ := strconv.Atoi(string(op[4]))
				functions = append(functions, replace_by_num_fun(num, sec_num))
			} else if op == "[oct]" {
				functions = append(functions, oct_fun())
			} else if op == "[bksp]" {
				functions = append(functions, bksp_fun())
			}
		}
		numbers := make([]int, 0)
		sum := 0
		for a := range len(functions) {
			for b := range len(functions) {
				for c := range len(functions) {
					res := functions[a](functions[b](functions[c](0)))
					if !slices.Contains(numbers, res) {
						numbers = append(numbers, res)
						sum += res
					}
				}
			}
		}
		fmt.Println(numbers)
		fmt.Println(sum)

		numbers = make([]int, 0)
		numbers = append(numbers, 0)
		fmt.Println(functions)
		get_all_nums(0, functions, &numbers)
		fmt.Println(len(numbers))
		sum = 0
		for _, n := range numbers {
			sum += n
		}
		fmt.Println(sum)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func get_all_nums(num int, functions []func(int) int, numbers *[]int) {
	for _, fun := range functions {
		res := fun(num)
		if !slices.Contains(*numbers, res) && res < 10000 {
			// fmt.Printf("%d %d\n", res, i)
			*numbers = append(*numbers, res)
			get_all_nums(res, functions, numbers)
		}
	}
	return
}
