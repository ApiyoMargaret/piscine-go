package piscine

func AtoiBase(s string, base string) int {
	if !isValidBaseForAtoi(base) {
		return 0
	}

	baseRunes := []rune(base)
	baseLen := len(baseRunes)
	result := 0

	for _, char := range s {
		digit := -1
		for i, b := range baseRunes {
			if b == char {
				digit = i
				break
			}
		}
		if digit == -1 {
			return 0
		}
		result = result*baseLen + digit
	}

	return result
}

func isValidBaseForAtoi(base string) bool {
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
