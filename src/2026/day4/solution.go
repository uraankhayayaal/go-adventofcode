package main

import (
	"fmt"
	"go-adventofcode/src/helpers"
	"log"
	"strings"
)

const tree = "#"

/*
 * Link: https://adventofcode.com/2026/day/4
 */
func Solution(inputFilePath string, mode string) {
	fmt.Println("Start of Solution of task 2026 day 4")

	lines, err := helpers.ReadFileLines(inputFilePath)
	if err != nil {
		log.Fatalf("Failed to read test file: %v", err)
	}

	barcodes := make([][]string, len(lines))

	for i, line := range lines {
		barcodes[i] = strings.Split(line, "")
	}

	sum := 0

	for i := 0; i < len(barcodes); i++ {
		barcodePrice := findMinimalPrice(barcodes[i])
		sum += barcodePrice
	}

	fmt.Println("Ответ:", sum)
}

func findMinimalPrice(barcode []string) int {
	price := 1

	for price < len(barcode) {
		if checkIfSubStrRepeatable(barcode, price) {
			return price
		}

		price++
	}

	return price
}

func checkIfSubStrRepeatable(barcode []string, price int) bool {
	repeatableParts := splitBySize(barcode, price)

	pattern := repeatableParts[0]

	for i := 0; i < len(pattern); i++ {
		word := pattern[i]
		for k := 1; k < len(repeatableParts); k++ {
			if k == len(repeatableParts)-1 && i >= len(repeatableParts[k]) {
				continue
			}
			if word == "?" {
				word = repeatableParts[k][i]
			}
			if word != repeatableParts[k][i] && repeatableParts[k][i] != "?" {
				return false
			}
		}
	}

	return true
}

func splitIntoN[T any](items []T, n int) [][]T {
	if n <= 0 {
		return nil
	}

	result := make([][]T, 0, n)
	baseSize := len(items) / n
	remainder := len(items) % n

	start := 0
	for i := range n {
		size := baseSize
		if i < remainder {
			size++
		}
		end := start + size
		if end > len(items) {
			end = len(items)
		}
		result = append(result, items[start:end])
		start = end
	}

	return result
}

func splitBySize[T any](items []T, n int) [][]T {
	if n <= 0 {
		return nil
	}

	result := make([][]T, 0, (len(items)+n-1)/n)
	for start := 0; start < len(items); start += n {
		end := min(start+n, len(items))
		result = append(result, items[start:end])
	}

	return result
}
