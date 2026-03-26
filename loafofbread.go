package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0

	for i < len(str) {
		count := 0
		group := ""

		for i < len(str) && count < 5 {
			if str[i] != ' ' {
				group += string(str[i])
				count++
			}
			i++
		}

		if group != "" {
			if result != "" {
				result += " "
			}
			result += group
		}

		if i < len(str) {
			i++
		}
	}

	return result + "\n"
}
