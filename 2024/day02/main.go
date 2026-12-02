package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func checkSafety(report []int) bool {
	isUnsafe := false
	isIncreasing := false
	for i, level := range report {
		if i == 0 {
			// check if it's increasing/decreasing
			if report[i+1]-level > 0 {
				isIncreasing = true
			}
			continue
		}
		difference := level - report[i-1]
		if !(math.Abs(float64(difference)) <= 3 && ((isIncreasing && difference > 0) || (!isIncreasing && difference < 0))) {
			isUnsafe = true
		}
	}

	return !isUnsafe
}

func part1(reports [][]int) {
	safe := 0

	for _, report := range reports {
		if checkSafety(report) {
			safe++
		}
	}
	fmt.Println(safe)
}

func part2(reports [][]int) {
	safe := 0

	for _, report := range reports {
		if checkSafety(report) {
			safe++
			continue
		}

		for x := range len(report) {
			var newReport []int
			// remove item with position x from report
			newReport = append(newReport, report[:x]...)
			newReport = append(newReport, report[x+1:]...)

			if checkSafety(newReport) {
				safe++
				break
			}
		}
	}
	fmt.Println(safe)
}

func main() {
	// parse input
	scanner := bufio.NewScanner(os.Stdin)

	var reports [][]int
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), " ")
		// map string to int
		var levels []int
		for _, part := range parts {
			level, err := strconv.Atoi(part)
			if err != nil {
				panic(err)
			}
			levels = append(levels, level)
		}
		reports = append(reports, levels)
	}

	part1(reports)
	part2(reports)
}
