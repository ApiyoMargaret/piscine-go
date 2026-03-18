package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printNV()
		return
	}

	baseRunes := []rune(base)
	baseLen := len(baseRunes)

	if nbr == 0 {
		z01.PrintRune(baseRunes[0])
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		// Handle the minimum int value
		if nbr == -9223372036854775808 {
			// Use a different approach for min int
			PrintNbrBaseRecursiveMin(nbr, baseLen, baseRunes)
			return
		}
		nbr = -nbr
	}

	PrintNbrBaseRecursive(nbr, baseLen, baseRunes)
}

func PrintNbrBaseRecursive(nbr int, baseLen int, baseRunes []rune) {
	if nbr >= baseLen {
		PrintNbrBaseRecursive(nbr/baseLen, baseLen, baseRunes)
	}
	z01.PrintRune(baseRunes[nbr%baseLen])
}

func PrintNbrBaseRecursiveMin(nbr int, baseLen int, baseRunes []rune) {
	if nbr <= -baseLen {
		PrintNbrBaseRecursiveMin(nbr/baseLen, baseLen, baseRunes)
	}
	z01.PrintRune(baseRunes[-(nbr % baseLen)])
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	runes := []rune(base)
	for i := 0; i < len(runes); i++ {
		if runes[i] == '+' || runes[i] == '-' {
			return false
		}
		for j := i + 1; j < len(runes); j++ {
			if runes[i] == runes[j] {
				return false
			}
		}
	}
	return true
}

func printNV() {
	z01.PrintRune('N')
	z01.PrintRune('V')
}
