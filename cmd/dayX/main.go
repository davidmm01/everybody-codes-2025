package main

import (
	_ "embed" // Required for the //go:embed directive
)

//go:embed inputs/part1.txt
var inputPart1 string

//go:embed inputs/part2.txt
var inputPart2 string

//go:embed inputs/part3.txt
var inputPart3 string

func part1() {
}

func part2() {
}

func part3() {
}

func main() {
	part1()
	part2()
	part3()
}
