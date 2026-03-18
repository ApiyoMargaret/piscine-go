package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	args := os.Args[1:]
	upper := false

	if args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	for _, arg := range args {
		num := 0
		sign := 1
		isNumber := true

		for i, ch := range arg {
			if i == 0 && ch == '-' {
				sign = -1
				continue
			}
			if ch < '0' || ch > '9' {
				isNumber = false
				break
			}
			num = num*10 + int(ch-'0')
		}

		num *= sign

		if !isNumber || num < 1 || num > 26 {
			z01.PrintRune(' ')
		} else {
			if upper {
				z01.PrintRune(rune('A' - 1 + num))
			} else {
				z01.PrintRune(rune('a' - 1 + num))
			}
		}
	}
	z01.PrintRune('\n')
}
