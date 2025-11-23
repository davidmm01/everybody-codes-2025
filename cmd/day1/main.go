package main

import (
	_ "embed" // Required for the //go:embed directive
	"fmt"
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
	p1InputSlice := strings.Split(inputPart1, "\n")
	names := strings.Split(p1InputSlice[0], ",")
	instructions := strings.Split(p1InputSlice[2], ",")

	currentIndex := 0
	minIndex := 0
	maxIndex := len(names) - 1

	for _, instruction := range instructions {
		// Going right -> direction is positive
		// Going left -> direction is negative
		direction := 1
		if strings.HasPrefix(instruction, "L") {
			direction = -1
		}

		magnitude, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(fmt.Errorf("bad input? err %w", err))
		}

		move := magnitude * direction

		currentIndex += move

		// account for possible maxouts
		if currentIndex < minIndex {
			currentIndex = minIndex
		} else if currentIndex > maxIndex {
			currentIndex = maxIndex
		}
	}

	fmt.Println("Part 1 - My name is:", names[currentIndex])
}

func part2() {
	p2InputSlice := strings.Split(inputPart2, "\n")
	names := strings.Split(p2InputSlice[0], ",")
	instructions := strings.Split(p2InputSlice[2], ",")

	currentIndex := 0

	for _, instruction := range instructions {
		// same as part 1
		// Going right -> direction is positive
		// Going left -> direction is negative
		direction := 1
		if strings.HasPrefix(instruction, "L") {
			direction = -1
		}

		magnitude, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(fmt.Errorf("bad input? err %w", err))
		}

		move := magnitude * direction

		currentIndex += move
		// fmt.Println("currentIndex pre mod", currentIndex)

		// because this one is going around in a circle, we can just treat
		// remainders of mod as the current position
		currentIndex = currentIndex % len(names)
		// fmt.Println("currentIndex post mod", currentIndex)
	}

	// if we get to the end and our representation of the position happens to be negative,
	// convert to the positive before lookup!
	if currentIndex < 0 {
		currentIndex += len(names)
	}
	fmt.Println("Part 2 - My name is:", names[currentIndex])
}

func part3() {
	p3InputSlice := strings.Split(inputPart3, "\n")
	names := strings.Split(p3InputSlice[0], ",")
	instructions := strings.Split(p3InputSlice[2], ",")

	for _, instruction := range instructions {
		// same as all other!
		// Going right -> direction is positive
		// Going left -> direction is negative
		direction := 1
		if strings.HasPrefix(instruction, "L") {
			direction = -1
		}

		magnitude, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(fmt.Errorf("bad input? err %w", err))
		}

		// same idea as part 2, but swapping around names instead of tracking an index
		move := (magnitude * direction) % len(names)
		if move < 0 {
			move += len(names)
		}

		tmp := names[0]
		names[0] = names[move]
		names[move] = tmp
	}

	fmt.Println("Part 3 - My name is:", names[0])
}

func main() {
	part1()
	part2()
	part3()
}
