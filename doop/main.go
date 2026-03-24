package main

import "os"

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := atoi(os.Args[1])
	b, ok2 := atoi(os.Args[3])
	op := os.Args[2]

	if !ok1 || !ok2 {
		return
	}

	switch op {
	case "+":
		res, ok := add(a, b)
		if !ok {
			return
		}
		printNbr(res)
	case "-":
		res, ok := sub(a, b)
		if !ok {
			return
		}
		printNbr(res)
	case "*":
		res, ok := mul(a, b)
		if !ok {
			return
		}
		printNbr(res)
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		printNbr(a / b)
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		printNbr(a % b)
	default:
		return
	}
}

func atoi(s string) (int, bool) {
	if s == "" {
		return 0, false
	}

	sign := 1
	i := 0

	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}

	if i >= len(s) {
		return 0, false
	}

	n := 0
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		d := int(s[i] - '0')

		// overflow check
		if n > (1<<63-1-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}

	return n * sign, true
}

func printNbr(n int) {
	if n == 0 {
		os.Stdout.Write([]byte{'0', '\n'})
		return
	}

	if n < 0 {
		os.Stdout.Write([]byte{'-'})
		n = -n
	}

	buf := []byte{}
	for n > 0 {
		buf = append([]byte{byte(n%10) + '0'}, buf...)
		n /= 10
	}
	buf = append(buf, '\n')
	os.Stdout.Write(buf)
}

func add(a, b int) (int, bool) {
	res := a + b
	if (b > 0 && res < a) || (b < 0 && res > a) {
		return 0, false
	}
	return res, true
}

func sub(a, b int) (int, bool) {
	res := a - b
	if (b < 0 && res < a) || (b > 0 && res > a) {
		return 0, false
	}
	return res, true
}

func mul(a, b int) (int, bool) {
	res := a * b
	if a != 0 && res/a != b {
		return 0, false
	}
	return res, true
}
