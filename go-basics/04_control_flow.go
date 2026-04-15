package main

import "fmt"

func main() {
	// --- if / else ---
	score := 85
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else {
		fmt.Println("Grade: C or below")
	}

	// if with initialization statement
	if n := 42; n%2 == 0 {
		fmt.Println(n, "is even")
	}

	// --- for loop (Go's only loop) ---
	// Basic for
	for i := 0; i < 3; i++ {
		fmt.Println("i =", i)
	}

	// While-style
	count := 0
	for count < 3 {
		fmt.Println("count =", count)
		count++
	}

	// Range over slice
	fruits := []string{"apple", "banana", "cherry"}
	for index, fruit := range fruits {
		fmt.Printf("%d: %s\n", index, fruit)
	}

	// Range, ignore index with _
	for _, fruit := range fruits {
		fmt.Println(fruit)
	}

	// --- switch ---
	day := "Monday"
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("Weekday")
	case "Saturday", "Sunday":
		fmt.Println("Weekend")
	default:
		fmt.Println("Unknown")
	}

	// Switch with no condition (like if-else chain)
	x := 15
	switch {
	case x < 10:
		fmt.Println("small")
	case x < 20:
		fmt.Println("medium")
	default:
		fmt.Println("large")
	}
}
