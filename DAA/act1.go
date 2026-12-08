package main

import (
	"fmt"
	"os"
	"strconv"
)

/*
Design and Analyis of Algorithm Activity 1

Given two integer variables x and y, compute their difference. Using a variable R,
determine its value based on the following conditions below:

	a. If the difference of the two integer is zero, compute R = 2x + 2y.
	b. If the difference of the two integer is positive, compute R = x + y.
	c. If the difference of the two integers is negative, compute R = x * y.

Psuedocode:

 1. Start.
 2. Declare variable x as integer.
 3. Declare variable y as integer.
 4. Declare variable R as integer.
 5. Read/input value of x.
 6. Read/input value of y.
 7. Declare variable diff as x - y.
 8. If diff = 0, assign R = 2x + 2y,
    Otherwise, if diff > 0, assign R = x + y,
    Otherwise, assign R = x *  y.
 9. Output/return value of R
 10. End.
*/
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
