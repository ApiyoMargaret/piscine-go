package piscine

func PrintDigits(n int) {
	if n < 0 {
		return
	}
	
	if n == 0 {
		PrintRune('0')
		PrintRune('\n')
		return
	}
	
	PrintDigitsRecursive(n)
	PrintRune('\n')
}

func PrintDigitsRecursive(n int) {
	if n == 0 {
		return
	}
	
	PrintDigitsRecursive(n / 10)
	PrintRune(rune('0' + (n % 10)))
}
