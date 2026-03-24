package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 40 + 2
	ptr.y = 20 + 1
}

func main() {
	points := &point{}
	setPoint(points)

	for _, ch := range "x = " {
		z01.PrintRune(ch)
	}

	x := points.x
	if x/10 != 0 {
		z01.PrintRune(rune('0' + x/10))
	}
	z01.PrintRune(rune('0' + x%10))

	for _, ch := range ", y = " {
		z01.PrintRune(ch)
	}

	y := points.y
	if y/10 != 0 {
		z01.PrintRune(rune('0' + y/10))
	}
	z01.PrintRune(rune('0' + y%10))

	z01.PrintRune('\n')
}
