package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	word := ""
	for _, char := range str {
		if char == ' ' {
			result[word]++
			word = ""
		} else {
			word += string(char)
		}
	}
	result[word]++

	return result
}
