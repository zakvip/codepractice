package main

import "fmt"

// Basic function: one input, one output
func greet(name string) string {
	return "Hello, " + name + "!"
}

// Multiple return values — very common in Go
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values
func minMax(nums []int) (min, max int) {
	min, max = nums[0], nums[0]
	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // "naked return" — returns named values
}

// Variadic function: accepts any number of arguments
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(greet("Go learner"))

	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", result)
	}

	_, err = divide(5, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Println("min:", min, "max:", max)

	fmt.Println("sum:", sum(1, 2, 3, 4, 5))
}
