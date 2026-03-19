package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	return PrintNbrBase(AtoiBase(nbr, baseFrom), baseTo)
}

func AtoiBase(s string, base string) int {
	if len(base) < 2 {
		return 0
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return 0
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return 0
			}
		}
	}
	result := 0
	for i := 0; i < len(s); i++ {
		digit := -1
		for j := 0; j < len(base); j++ {
			if s[i] == base[j] {
				digit = j
				break
			}
		}
		if digit == -1 {
			return 0
		}
		result = result*len(base) + digit
	}
	return result
}

func PrintNbrBase(nbr int, base string) string {
	if len(base) < 2 {
		return ""
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return ""
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return ""
			}
		}
	}
	if nbr == 0 {
		return string(base[0])
	}
	result := ""
	baseLen := len(base)
	for nbr > 0 {
		result = string(base[nbr%baseLen]) + result
		nbr /= baseLen
	}
	return result
}
