package piscine

func Atoi(s string) int {
	result := 0

	for i := 0; i < len(s); i++ {
		// Check if the character is a digit
		if s[i] < '0' || s[i] > '9' {
			return 0
		}

		// Convert character to its numeric value
		digit := int(s[i] - '0')

		// Build the number: result = result * 10 + digit
		result = result*10 + digit
	}

	return result
}
