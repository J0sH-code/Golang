package main

import (
	"fmt"
	"slices"
)

func main() {
	numbers := []int{2, 5, 7, 0, 8, 12, 0, 3, 0, 18, 9}

	var queue1 []int
	var stack1 []int

	for _, num := range numbers {
		stack1 = append(stack1, num)
		queue1 = append(queue1, num)

		if num == 0 {
			num = stack1[len(stack1)-1]
			stack1 = slices.Delete(stack1, len(stack1)-1, len(stack1))
			queue1 = append(queue1, num)
		} else {
			num = queue1[0]
			queue1 = slices.Delete(queue1, 0, 1)
			stack1 = append(stack1, num)
		}
	}

	for _, item := range queue1 {
		fmt.Printf("%d, ", item)
	}
	fmt.Println()
	for _, item := range stack1 {
		fmt.Printf("%d, ", item)
	}
}
