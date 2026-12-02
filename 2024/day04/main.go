package main

import (
	"bufio"
	"fmt"
	"os"
)

func part1(lines []string) {
	size := len(lines[0])

	count := 0

	for i := 0; i < len(lines); i++ {
		for j := 0; j < size; j++ {
			if j+3 < size {
				// find XMAS horizontally
				if lines[i][j] == 'X' && lines[i][j+1] == 'M' && lines[i][j+2] == 'A' && lines[i][j+3] == 'S' {
					count += 1
				}

				// find XMAS horizontally in reverse
				if lines[i][j] == 'S' && lines[i][j+1] == 'A' && lines[i][j+2] == 'M' && lines[i][j+3] == 'X' {
					count += 1
				}
			}

			// find XMAS vertically
			if i+3 < len(lines) {
				if lines[i][j] == 'X' && lines[i+1][j] == 'M' && lines[i+2][j] == 'A' && lines[i+3][j] == 'S' {
					count += 1
				}

				// find XMAS vertically in reverse
				if lines[i][j] == 'S' && lines[i+1][j] == 'A' && lines[i+2][j] == 'M' && lines[i+3][j] == 'X' {
					count += 1
				}
			}

			// find XMAS diagonally /
			if i+3 < len(lines) && j+3 < size {
				if lines[i][j] == 'X' && lines[i+1][j+1] == 'M' && lines[i+2][j+2] == 'A' && lines[i+3][j+3] == 'S' {
					count += 1
				}

				// find XMAS diagonally / in reverse
				if lines[i][j] == 'S' && lines[i+1][j+1] == 'A' && lines[i+2][j+2] == 'M' && lines[i+3][j+3] == 'X' {
					count += 1
				}
			}

			// find XMAS diagonally \
			if i+3 < len(lines) && j-3 >= 0 {
				if lines[i][j] == 'X' && lines[i+1][j-1] == 'M' && lines[i+2][j-2] == 'A' && lines[i+3][j-3] == 'S' {
					count += 1
				}

				// find XMAS diagonally \ in reverse
				if lines[i][j] == 'S' && lines[i+1][j-1] == 'A' && lines[i+2][j-2] == 'M' && lines[i+3][j-3] == 'X' {
					count += 1
				}
			}
		}
	}

	fmt.Println(count)
}

// 1872 too low
func part2(lines []string) {
	size := len(lines[0])

	count := 0

	for i := 0; i < len(lines); i++ {
		for j := 0; j < size; j++ {
			found := false

			// find MAX diagonally \
			if i+2 < len(lines) && j+2 < size {
				if lines[i][j] == 'M' && lines[i+1][j+1] == 'A' && lines[i+2][j+2] == 'S' {
					found = true
				}

				// find MAX diagonally \ in reverse
				if lines[i][j] == 'S' && lines[i+1][j+1] == 'A' && lines[i+2][j+2] == 'M' {
					found = true
				}

				if found {
					// find MAX diagonally /
					if lines[i][j+2] == 'M' && lines[i+1][j+1] == 'A' && lines[i+2][j] == 'S' {
						count += 1
					}

					// find MAX diagonally / in reverse
					if lines[i][j+2] == 'S' && lines[i+1][j+1] == 'A' && lines[i+2][j] == 'M' {
						count += 1
					}
				}
			}
		}
	}
	fmt.Println(count)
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
