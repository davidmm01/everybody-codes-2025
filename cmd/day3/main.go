package main

import (
	_ "embed" // Required for the //go:embed directive
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed inputs/part1.txt
var inputPart1 string

//go:embed inputs/part2.txt
var inputPart2 string

//go:embed inputs/part3.txt
var inputPart3 string

func part1() {
	numbersStrSlice := strings.Split(inputPart1, ",")
	var numbers []int
	for _, numberStr := range numbersStrSlice {
		number, err := strconv.Atoi(numberStr)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}

	slices.Sort(numbers)
	slices.Reverse(numbers)

	biggestSet := []int{}
	biggestSetSum := 0
	for i := range len(numbers) {
		if len(biggestSet) == 0 {
			biggestSet = append(biggestSet, numbers[i])
			biggestSetSum += numbers[i]
			continue
		}

		if numbers[i] != biggestSet[len(biggestSet)-1] {
			biggestSet = append(biggestSet, numbers[i])
			biggestSetSum += numbers[i]
		}
	}

	fmt.Println("part 1:", biggestSetSum)
}

func part2() {
	// numbersStrSlice := strings.Split("4,51,13,64,57,51,82,57,16,88,89,48,32,49,49,2,84,65,49,43,9,13,2,3,75,72,63,48,61,14,40,77", ",")
	numbersStrSlice := strings.Split(inputPart2, ",")
	var numbers []int
	for _, numberStr := range numbersStrSlice {
		number, err := strconv.Atoi(numberStr)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}

	slices.Sort(numbers)
	smallestSet := []int{}
	smallestSetSum := 0
	for _, number := range numbers {
		if len(smallestSet) == 0 {
			smallestSet = append(smallestSet, number)
			smallestSetSum += number
			continue
		}

		if number != smallestSet[len(smallestSet)-1] {
			smallestSet = append(smallestSet, number)
			smallestSetSum += number
		}

		if len(smallestSet) == 20 {
			break
		}
	}

	fmt.Println("part 2:", smallestSetSum)
}

func part3() {
	numbersStrSlice := strings.Split(inputPart3, ",")
	var numbers []int
	for _, numberStr := range numbersStrSlice {
		number, err := strconv.Atoi(numberStr)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}

	slices.Sort(numbers)
	slices.Reverse(numbers)

	sets := [][]int{}

Outer:
	for _, number := range numbers {
		// gotcha! initially i was doing `for _, set := range sets` here,
		// but that only updates copies not the underlying slice!
		for i := range len(sets) {
			// Case 1 - a set exists that the number fits into
			if sets[i][len(sets[i])-1] > number {
				sets[i] = append(sets[i], number)
				continue Outer
			}
		}

		// case 2 - the number didn't fit in any existing set, so we need to make a new one for it
		// This is also the initial case handling
		sets = append(sets, []int{number})
	}

	fmt.Println("part 3:", len(sets))
}

func main() {
	part1()
	part2()
	part3()
}
