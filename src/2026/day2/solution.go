package main

import (
	"fmt"
	"go-adventofcode/src/helpers"
	"log"
	"strings"
	"unicode/utf8"
)

/*
 * Link: https://adventofcode.com/2026/day/2
 */
func Solution(inputFilePath string, mode string) {
	fmt.Println("Start of Solution of task 2026 day 2")

	lines, err := helpers.ReadFileLines(inputFilePath)
	if err != nil {
		log.Fatalf("Failed to read test file: %v", err)
	}

	way := string([]rune(lines[0])[1:])
	points := lines[1]

	sum := 0

	for len(points) > 0 {
		maxDistance := 0
		maxDistanceIndex := 0
		// ищем из тех что остаются в инструкции
		for i := range points {
			byteIdx := strings.IndexRune(way, []rune(points)[i])
			if byteIdx == -1 {
				way = way + lines[0]
				byteIdx = strings.IndexRune(way, []rune(points)[i])
			}
			distance := utf8.RuneCountInString(way[:byteIdx]) + 1
			if maxDistance < distance {
				maxDistance = distance
				maxDistanceIndex = i
			}
		}

		// после нахождения макс нужно обновить путь и записать растояние
		fmt.Println("Step:", string([]rune(points)[maxDistanceIndex]))

		point := []rune(points)[maxDistanceIndex]

		points = removeChar(points, maxDistanceIndex)

		// тут идет расчет и он верный
		byteIdx := strings.IndexRune(way, point)
		if byteIdx == -1 {
			way = way + lines[0]
		}

		byteIdx = strings.IndexRune(way, point)
		runeIdx := utf8.RuneCountInString(way[:byteIdx]) + 1
		sum = sum + runeIdx
		way = string([]rune(way)[runeIdx:])
		fmt.Println("Step d:", runeIdx)
	}

	fmt.Println("Ответ:", sum)
}

func removeCharAt(s string, i int) string {
	r := []rune(s)
	if i < 0 || i >= len(r) {
		return s
	}
	r = append(r[:i], r[i+1:]...)
	return string(r)
}

func swapChars(s string, i, j int) string {
	r := []rune(s)
	if i < 0 || j < 0 || i >= len(r) || j >= len(r) {
		return s
	}
	r[i], r[j] = r[j], r[i]
	return string(r)
}

func moveToFrontASCII(s string, i int) string {
	if i <= 0 || i >= len(s) {
		return s
	}
	return string(s[i]) + s[:i] + s[i+1:]
}

func removeChar(s string, i int) string {
	r := []rune(s)
	// Проверка границ, чтобы избежать паники
	if i < 0 || i >= len(r) {
		return s
	}
	return string(append(r[:i], r[i+1:]...))
}
