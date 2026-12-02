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

func parseInt(str string) int {
	i, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return i
}

func part1(left []int, right []int) {
	slices.Sort(left)
	slices.Sort(right)

	sum := 0
	for i, l := range left {
		sum += int(math.Abs(float64(l - right[i])))
	}
	fmt.Println(sum)
}

func part2(left []int, right []int) {
	slices.Sort(left)
	slices.Sort(right)

	sum := 0
	for _, l := range left {
		count := 0
		for _, r := range right {
			if l == r {
				count += 1
			}
		}
		sum += l * count
	}
	fmt.Println(sum)
}

func main() {
	// parse input
	scanner := bufio.NewScanner(os.Stdin)

	var left []int
	var right []int

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), "   ")
		if len(parts) != 2 {
			panic("invalid input")
		}

		left = append(left, parseInt(parts[0]))
		right = append(right, parseInt(parts[1]))
	}

	part1(left, right)
	part2(left, right)
}
