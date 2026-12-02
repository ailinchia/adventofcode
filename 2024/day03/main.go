package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func parseInt(str string) int {
	i, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return i
}

func part1(lines []string) {
	// regex mul(X,Y) where X and Y are 1-3 digit numbers
	re, err := regexp.Compile(`mul\((\d{1,3}),(\d{1,3})\)`)
	if err != nil {
		panic(err)
	}

	sum := 0
	for _, line := range lines {
		// find all matches
		matches := re.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			// get the 2 numbers
			x := match[1]
			y := match[2]
			// convert to int
			xInt := parseInt(x)
			yInt := parseInt(y)

			sum += xInt * yInt
		}
	}
	println(sum)
}

// 113908771 too high
func part2(lines []string) {
	// search for mul(X,Y), do() or don't()
	re, err := regexp.Compile(`(mul\((\d{1,3}),(\d{1,3})\)|do\(\)|don't\(\))`)
	// regex mul(X,Y) where X and Y are 1-3 digit numbers
	// re, err := regexp.Compile(`mul\((\d{1,3}),(\d{1,3})\)`)
	if err != nil {
		panic(err)
	}

	sum := 0
	enabled := true
	for _, line := range lines {
		// find all matches
		matches := re.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			fmt.Println(match)
			if match[0] == "do()" {
				enabled = true
			} else if match[0] == "don't()" {
				enabled = false
			} else {
				fmt.Printf("enabled=%v match=%v\n", enabled, match)
				if enabled {
					// get the 2 numbers
					x := match[2]
					y := match[3]

					// convert to int
					xInt := parseInt(x)
					yInt := parseInt(y)

					sum += xInt * yInt
				}
			}
		}
	}
	println(sum)
}

func main() {
	// parse input
	scanner := bufio.NewScanner(os.Stdin)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	part1(lines)
	part2(lines)
}
