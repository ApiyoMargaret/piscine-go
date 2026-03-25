package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	if str == "" {
		return result
	}

	word := ""
	for _, char := range str {
		if char == ' ' {
			if word != "" {
				result[word]++
				word = ""
			}
		} else {
			word += string(char)
		}
	}

	if word != "" {
		result[word]++
	}

	return result
}
