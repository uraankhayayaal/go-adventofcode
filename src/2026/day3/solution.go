package main

import (
	"fmt"
	"go-adventofcode/src/helpers"
	"log"
	"strings"
)

const tree = "#"

/*
 * Link: https://adventofcode.com/2026/day/3
 */
func Solution(inputFilePath string, mode string) {
	fmt.Println("Start of Solution of task 2026 day 3")

	lines, err := helpers.ReadFileLines(inputFilePath)
	if err != nil {
		log.Fatalf("Failed to read test file: %v", err)
	}

	forest := make([][]string, len(lines))

	for i, line := range lines {
		forest[i] = strings.Split(line, "")
	}

	h := len(forest)
	w := len(forest[0])

	sum := 0

	for size := 1; size < min(h, w); size++ {
		for rotation := 0; rotation < min(h, w); rotation++ {
			for x := 0; x < len(forest)-size; x++ {
				for y := 0; y < len(forest[x])-size; y++ {
					if isSquare(size, rotation, x, y, &forest) {
						sum++
					}
				}
			}
		}
	}

	fmt.Println("Ответ:", sum)
}

func isSquare(size int, rotation int, x int, y int, forest *[][]string) bool {
	if forest == nil || x < 0 || y < 0 || size < 0 || rotation < 0 {
		return false
	}

	if len(*forest) <= x+size+rotation || len(*forest) <= y+size+rotation {
		return false
	}

	if len((*forest)[x]) <= y+size+rotation || len((*forest)[x+size+rotation]) <= y+size {
		return false
	}

	return (*forest)[x][y+rotation] == tree &&
		(*forest)[x+size][y] == tree &&
		(*forest)[x+rotation][y+size+rotation] == tree &&
		(*forest)[x+size+rotation][y+size] == tree
}
