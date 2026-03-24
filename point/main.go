package main

import "github.com/01-edu/z01"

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
	resultx := [8]rune{120, 32, 61, 32, 52, 50, 44, 32}
	resulty := [6]rune{121, 32, 61, 32, 50, 49}
	for _, char := range resultx {
		z01.PrintRune(char)
	}
	for _, v := range resulty {
		z01.PrintRune(v)
	}
	z01.PrintRune('\n')
}
