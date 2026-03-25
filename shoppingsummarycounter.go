package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	word := ""
	for i, char := range str {
		if char == ' ' {
			result[word]++
			word = ""
		} else {
			word += string(char)
		}
		if i == len(str)-1 {
			result[word]++
		}
	}

	return result
}
