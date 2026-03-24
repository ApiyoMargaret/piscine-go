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

func main() {
	points := &point{}
	setPoint(points)

	for _, ch := range "x = " {
		z01.PrintRune(ch)
	}
	for _, ch := range "42" {
		z01.PrintRune(ch)
	}
	for _, ch := range ", y = " {
		z01.PrintRune(ch)
	}
	for _, ch := range "21" {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
