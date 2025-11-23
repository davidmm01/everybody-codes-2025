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

type complexNumber struct {
	x int
	y int
}

func addition(a, b complexNumber) complexNumber {
	return complexNumber{
		x: a.x + b.x,
		y: a.y + b.y,
	}
}

func multiplication(a, b complexNumber) complexNumber {
	// [X1,Y1] * [X2,Y2] = [X1 * X2 - Y1 * Y2, X1 * Y2 + Y1 * X2]
	return complexNumber{
		x: (a.x * b.x) - (a.y * b.y),
		y: (a.x * b.y) + (a.y * b.x),
	}
}

func division(a, b complexNumber) complexNumber {
	return complexNumber{
		x: a.x / b.x,
		y: a.y / b.y,
	}
}

func getA(input string) complexNumber {
	input, _ = strings.CutPrefix(input, "A=[")
	input, _ = strings.CutSuffix(input, "]")
	nums := strings.Split(input, ",")
	x, err := strconv.Atoi(nums[0])
	if err != nil {
		panic(err)
	}
	y, err := strconv.Atoi(nums[1])
	if err != nil {
		panic(err)
	}
	return complexNumber{
		x: x,
		y: y,
	}
}

func part1() {
	a := getA(inputPart1)

	// Begin by setting the result to [0,0]
	result := complexNumber{0, 0}

	//Then, complete three cycles of the following operations:
	for range 3 {
		// 1. Multiply the result by itself.
		result = multiplication(result, result)
		// 2. Divide the result by [10,10]
		result = division(result, complexNumber{10, 10})
		// 3. Add A to the result.
		result = addition(result, a)
	}

	fmt.Printf("part 1: [%d,%d]\n", result.x, result.y)
}

func outOfBounds(yolo complexNumber) bool {
	return yolo.x > 1000000 || yolo.y > 1000000 || yolo.x < -1000000 || yolo.y < -1000000
}

func part2() {
	a := getA(inputPart2)

	toEngrave := 0

	for j := range 101 {
		for i := range 101 {
			pointUnderExamination := addition(a, complexNumber{i * 10, j * 10})

			checkResult := complexNumber{0, 0}
			valid := true
			for range 100 {
				checkResult = multiplication(checkResult, checkResult)
				checkResult = division(checkResult, complexNumber{100000, 100000})
				checkResult = addition(checkResult, pointUnderExamination)
				if outOfBounds(checkResult) {
					valid = false
					break
				}
			}
			if valid {
				toEngrave++
			}
		}
	}

	fmt.Println("part 2:", toEngrave)
}

// Exact same as part 2, just bumping the ranges to 1001 from 101
// and cutting the factor per step from 10 to 1.
// You could make this generic across both parts, but i dont care enough
// to do that right now.
func part3() {
	a := getA(inputPart3)

	toEngrave := 0

	for j := range 1001 {
		for i := range 1001 {
			pointUnderExamination := addition(a, complexNumber{i, j})

			checkResult := complexNumber{0, 0}
			valid := true
			for range 100 {
				checkResult = multiplication(checkResult, checkResult)
				checkResult = division(checkResult, complexNumber{100000, 100000})
				checkResult = addition(checkResult, pointUnderExamination)
				if outOfBounds(checkResult) {
					valid = false
					break
				}
			}
			if valid {
				toEngrave++
			}
		}
	}

	fmt.Println("part 3:", toEngrave)

}

func main() {
	part1()
	part2()
	part3()
}
