package main

import (
	"fmt"
	"math"
)

// Interface: defines a set of methods
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// Function accepting any Shape
func printInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

func main() {
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
	}

	for _, s := range shapes {
		printInfo(s)

		// Type switch: check concrete type at runtime
		switch v := s.(type) {
		case Circle:
			fmt.Println("  Circle with radius", v.Radius)
		case Rectangle:
			fmt.Println("  Rectangle", v.Width, "x", v.Height)
		}
	}

	// Empty interface (any) accepts any value
	var anything interface{} = "hello"
	fmt.Println(anything)
	anything = 42
	fmt.Println(anything)
}
