package piscine

func ToLower(s string) string {
	runes := []rune(s)

	for i, char := range runes {
		if char >= 'A' && char <= 'Z' {
			runes[i] = char + 32
		}
	}

	return string(runes)
}
