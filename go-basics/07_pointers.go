package main

import "fmt"

func double(n *int) {
	*n = *n * 2 // dereference to read/write the value
}

func main() {
	x := 10
	p := &x // p is a pointer to x

	fmt.Println("x =", x)
	fmt.Println("address of x:", p)
	fmt.Println("value at p:", *p) // dereference

	// Modify via pointer
	*p = 99
	fmt.Println("x after *p = 99:", x)

	// Pass pointer to function
	n := 5
	double(&n)
	fmt.Println("n after double:", n) // 10

	// new() allocates zeroed memory and returns a pointer
	ptr := new(int)
	*ptr = 42
	fmt.Println("new int:", *ptr)

	// Go has no pointer arithmetic — this keeps it safe
}
