package main

import "fmt"

// Struct: custom type grouping related fields
type Person struct {
	Name string
	Age  int
}

// Method on Person (value receiver — gets a copy)
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s, age %d", p.Name, p.Age)
}

// Method with pointer receiver — can modify the struct
func (p *Person) Birthday() {
	p.Age++
}

// Struct embedding (like inheritance)
type Employee struct {
	Person       // embedded struct
	Company string
	Salary  float64
}

func main() {
	// Create struct
	alice := Person{Name: "Alice", Age: 30}
	fmt.Println(alice.Greet())

	alice.Birthday()
	fmt.Println("After birthday:", alice.Age)

	// Anonymous struct (one-off)
	point := struct{ X, Y int }{X: 3, Y: 4}
	fmt.Println("Point:", point)

	// Embedded struct
	emp := Employee{
		Person:  Person{Name: "Bob", Age: 25},
		Company: "Acme",
		Salary:  75000,
	}
	// Fields promoted from embedded struct
	fmt.Println(emp.Name, "works at", emp.Company)
	fmt.Println(emp.Greet()) // method also promoted
}
