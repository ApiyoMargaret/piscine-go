package piscine

func Split(s, sep string) []string {
	var result []string
	sepLen := len(sep)
	
	if sepLen == 0 {
		return nil
	}
	
	start := 0
	for i := 0; i <= len(s)-sepLen; i++ {
		if s[i:i+sepLen] == sep {
			if start < i {
				result = append(result, s[start:i])
			}
			start = i + sepLen
			i = start - 1
		}
	}
	
	if start < len(s) {
		result = append(result, s[start:])
	}
	
	return result
}
