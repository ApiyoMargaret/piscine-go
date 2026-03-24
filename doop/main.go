package main

import (
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, err1 := strconv.Atoi(os.Args[1])
	operator := os.Args[2]
	b, err2 := strconv.Atoi(os.Args[3])

	if err1 != nil || err2 != nil {
		return
	}

	if operator == "/" && b == 0 {
		os.Stdout.WriteString("No division by 0\n")
		return
	}
	if operator == "%" && b == 0 {
		os.Stdout.WriteString("No modulo by 0\n")
		return
	}

	var result int
	switch operator {
	case "+":
		if (a > 0 && b > 0 && a > 9223372036854775807-b) || (a < 0 && b < 0 && a < -9223372036854775808-b) {
			return
		}
		result = a + b
	case "-":
		if (a > 0 && b < 0 && a > 9223372036854775807+b) || (a < 0 && b > 0 && a < -9223372036854775808+b) {
			return
		}
		result = a - b
	case "*":
		if a != 0 && b != 0 {
			if (a > 0 && b > 0 && a > 9223372036854775807/b) ||
				(a > 0 && b < 0 && b < -9223372036854775808/a) ||
				(a < 0 && b > 0 && a < -9223372036854775808/b) ||
				(a < 0 && b < 0 && a < 9223372036854775807/b) {
				return
			}
		}
		result = a * b
	case "/":
		result = a / b
	case "%":
		result = a % b
	default:
		return
	}

	os.Stdout.WriteString(strconv.Itoa(result) + "\n")
}
