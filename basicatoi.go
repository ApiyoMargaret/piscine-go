package piscine

func BasicAtoi(s string) int {
	result := 0

	for i := 0; i < len(s); i++ {
		// Convert character to its numeric value
		digit := int(s[i] - '0')

		// Build the number: result = result * 10 + digit
		result = result*10 + digit
	}

	return result
}
