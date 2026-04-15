package main

import "fmt"

func main() {
	// Explicit type declaration
	var name string = "Alice"
	var age int = 30
	var height float64 = 5.6
	var isStudent bool = true

	// Short declaration (Go infers the type) — most common style
	city := "New York"
	score := 95

	// Multiple assignment
	x, y := 10, 20

	// Constants
	const Pi = 3.14159

	fmt.Println(name, age, height, isStudent)
	fmt.Println(city, score)
	fmt.Println(x, y)
	fmt.Println("Pi =", Pi)

	// Zero values: uninitialized variables get a default
	var zero int     // 0
	var empty string // ""
	var flag bool    // false
	fmt.Println(zero, empty, flag)
}
