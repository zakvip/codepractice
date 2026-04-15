package main

import "fmt"

func main() {
	// --- Arrays (fixed size) ---
	var arr [3]int = [3]int{10, 20, 30}
	fmt.Println("Array:", arr, "len:", len(arr))

	// --- Slices (dynamic, built on arrays — use these!) ---
	s := []int{1, 2, 3}
	s = append(s, 4, 5)       // grow it
	fmt.Println("Slice:", s)

	// Slice of a slice
	fmt.Println("s[1:3] =", s[1:3]) // [2 3]

	// make: create slice with length and capacity
	s2 := make([]int, 3, 5)
	fmt.Printf("len=%d cap=%d %v\n", len(s2), cap(s2), s2)

	// 2D slice
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println("Matrix row 0:", matrix[0])

	// --- Maps (key-value store) ---
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
	}
	ages["Charlie"] = 35         // add
	delete(ages, "Bob")          // delete

	fmt.Println("Ages:", ages)
	fmt.Println("Alice's age:", ages["Alice"])

	// Check if key exists
	age, ok := ages["Bob"]
	if ok {
		fmt.Println("Bob:", age)
	} else {
		fmt.Println("Bob not found")
	}

	// Iterate over map
	for name, age := range ages {
		fmt.Printf("%s is %d years old\n", name, age)
	}
}
