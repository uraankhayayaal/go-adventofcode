package main

import (
	"cmp"
	"fmt"
	"go-adventofcode/src/helpers"
	"log"
	"slices"
	"strconv"
)

/*
 * Link: https://adventofcode.com/2026/day/1
 */
func Solution(inputFilePath string, mode string) {
	fmt.Println("Start of Solution of task 2026 day 1")

	lines, err := helpers.ReadFileLines(inputFilePath)
	if err != nil {
		log.Fatalf("Failed to read test file: %v", err)
	}

	countOfNumber := make(map[int]int)

	for _, line := range lines {
		number, err := strconv.Atoi(line)
		if err != nil {
			// обработка ошибки (например, если в строке не число)
			fmt.Println("Ошибка:", err)
			return
		}

		_, ok := countOfNumber[number]
		if ok {
			countOfNumber[number]++
		} else {
			countOfNumber[number] = 1
		}
	}

	top3 := top3KeysByValueDesc(countOfNumber)

	fmt.Println("Ответ:", multiplyAll(top3))
}

func top3KeysByValueDesc(mmap map[int]int) []int {
	keys := make([]int, 0, len(mmap))
	for k := range mmap {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b int) int {
		if c := cmp.Compare(mmap[a], mmap[b]); c != 0 {
			return c // сортируем по значению по убыванию
		}
		return cmp.Compare(b, a) // при равных значениях — меньший ключ выше
	})

	if len(keys) > 3 {
		return keys[:3]
	}
	return keys
}

func multiplyAll(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	res := 1
	for _, v := range nums {
		res *= v
	}
	return res
}
