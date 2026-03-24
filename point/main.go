package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func printInt(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	printDigits(n)
}

func printDigits(n int) {
	if n >= 10 {
		printDigits(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}

func main() {
	points := &point{}
	setPoint(points)

	// Print "x = 42, y = 21"
	xStr := "x = "
	yStr := ", y = "
	newline := "\n"

	for _, ch := range xStr {
		z01.PrintRune(ch)
	}
	printInt(points.x)
	for _, ch := range yStr {
		z01.PrintRune(ch)
	}
	printInt(points.y)
	for _, ch := range newline {
		z01.PrintRune(ch)
	}
}
