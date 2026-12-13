package main

import (
	"fmt"
	"go-adventofcode/src/helpers"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var ADD = regexp.MustCompile(`\[(\d+)\]`)
var MULTIPLY = regexp.MustCompile(`\[\*(\d+)\]`)
var DIV = regexp.MustCompile(`\[/(\d+)\]`)
var REPLACE = regexp.MustCompile(`\[(\d+)->(\d+)\]`)
var OCT = regexp.MustCompile(`\[oct\]`)
var BKSP = regexp.MustCompile(`\[bksp\]`)

type Operation struct {
	Code     string
	IsValued bool
	Value1   int
	Value2   int
	Calc     func(input int) int
}

/*
 * Link: https://adventofcode.com/2026/day/5
 */
func Solution(inputFilePath string, mode string) {
	fmt.Println("Start of Solution of task 2026 day 5")

	lines, err := helpers.ReadFileLines(inputFilePath)
	if err != nil {
		log.Fatalf("Failed to read test file: %v", err)
	}

	instructions := strings.Split(lines[0], " ")

	operations := make([]Operation, len(instructions))

	for i, instruction := range instructions {
		op, err := identityOperation(instruction)
		if err == nil {
			operations[i] = op
		}
	}

	var usedNumbers []int
	usedNumbers = append(usedNumbers, 0)
	prevNumbersCount := 1

	for true {
		prevNumbersCount = len(usedNumbers)
		for _, value := range usedNumbers {
			for _, op := range operations {
				nextNumber := op.Calc(value)
				if slices.Contains(usedNumbers, nextNumber) {
					continue
				}
				usedNumbers = append(usedNumbers, nextNumber)
			}
		}
		// fmt.Println("usedNumbers", usedNumbers)
		if prevNumbersCount == len(usedNumbers) {
			break
		}
	}

	fmt.Println("Ответ:", sum(usedNumbers))
}

func identityOperation(instruction string) (Operation, error) {
	var m []string

	switch {
	case func() bool { m = ADD.FindStringSubmatch(instruction); return m != nil }():
		val, _ := strconv.Atoi(m[1])
		return Operation{
			Code:     "ADD",
			IsValued: true,
			Value1:   val,
			Calc: func(input int) int {
				s := strconv.Itoa(input) + strconv.Itoa(val)
				if len(s) > 4 {
					return input
				}
				output, _ := strconv.Atoi(s)
				return output
			},
		}, nil
	case func() bool { m = MULTIPLY.FindStringSubmatch(instruction); return m != nil }():
		val, _ := strconv.Atoi(m[1])
		return Operation{
			Code:     "MULTIPLY",
			IsValued: true,
			Value1:   val,
			Calc: func(input int) int {
				output := input * val
				if output > 9999 {
					return input
				}
				return output
			},
		}, nil
	case func() bool { m = DIV.FindStringSubmatch(instruction); return m != nil }():
		val, _ := strconv.Atoi(m[1])
		return Operation{
			Code:     "DIV",
			IsValued: true,
			Value1:   val,
			Calc: func(input int) int {
				output := input / val
				if output > 9999 {
					return input
				}
				return output
			},
		}, nil
	case func() bool { m = REPLACE.FindStringSubmatch(instruction); return m != nil }():
		val1, _ := strconv.Atoi(m[1])
		val2, _ := strconv.Atoi(m[2])
		return Operation{
			Code:     "REPLACE",
			IsValued: true,
			Value1:   val1,
			Value2:   val2,
			Calc: func(input int) int {
				s := strconv.Itoa(input)
				f := strconv.Itoa(val1)
				t := strconv.Itoa(val2)
				res := strings.ReplaceAll(s, f, t)
				if len(res) > 4 {
					return input
				}
				output, _ := strconv.Atoi(res)
				return output
			},
		}, nil
	case OCT.MatchString(instruction):
		return Operation{
			Code:     "OCT",
			IsValued: false,
			Calc: func(input int) int {
				octStr := strconv.FormatInt(int64(input), 8)
				if len(octStr) > 4 {
					return input
				}
				output, _ := strconv.Atoi(octStr)
				return output
			},
		}, nil
	case BKSP.MatchString(instruction):
		return Operation{
			Code:     "BKSP",
			IsValued: false,
			Calc: func(input int) int {
				output := input / 10
				if output > 9999 {
					return input
				}
				return output
			},
		}, nil
	}

	return Operation{}, fmt.Errorf("No match operation")
}

func uniquePreserveOrder(nums []int) []int {
	seen := make(map[int]struct{}, len(nums))
	res := make([]int, 0, len(nums))

	for _, n := range nums {
		if _, exists := seen[n]; !exists {
			seen[n] = struct{}{}
			res = append(res, n)
		}
	}
	return res
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
