package piscine

func PrintDigits(n int) {
	if n < 0 {
		return
	}

	if n == 0 {
		print("0\n")
		return
	}

	var digits []rune
	for n > 0 {
		digit := n % 10
		digits = append([]rune{rune('0' + digit)}, digits...)
		n = n / 10
	}

	for _, d := range digits {
		print(string(d))
	}
	print("\n")
}
