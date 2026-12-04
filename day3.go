package main

import (
	"aoc26/utils"
	"fmt"
)

func countSquares(path string) (int, error) {
	squares := 0
	lines := utils.ReadInput(path)
	totalRows := len(lines)
	if len(lines) <= 0 {
		return -1, fmt.Errorf("no columns")
	}
	totalColumns := len(lines[0])
	for row, trees := range lines {
		for column := range trees {
			if lines[row][column] == '#' {
				// check corners
				for d := 1; row+d < totalRows && column+d < totalColumns; d++ {
					if lines[row][column+d] == '#' { // top right
						if lines[row+d][column] == '#' { // bottom left
							if lines[row+d][column+d] == '#' { // bottom right
								squares += 1
							}
						}
					}
				}
			}
		}
	}
	return squares, nil
}

func main() {
	result, err := countSquares("day3/input")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)
}
