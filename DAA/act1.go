package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run act1.go <number1> <number2>")
		return
	}

	x, err := strconv.Atoi(os.Args[1])
	if err != nil {
		return
	}

	y, err := strconv.Atoi(os.Args[2])
	if err != nil {
		return
	}

	var solution string
	var R int

	if diff := x - y; diff == 0 {
		R = 2*x + 2*y
		solution = "R = 2x + 2y"
	} else if diff > 0 {
		R = x + y
		solution = "R = x + y"
	} else {
		R = x * y
		solution = "R = x * y"
	}

	fmt.Printf("(%s) Algorithm result = %d \n", solution, R)
}
