package piscine

func Compact(ptr *[]string) int {
	slice := *ptr
	count := 0

	for _, v := range slice {
		if v != "" {
			count++
		}
	}

	result := make([]string, count)
	index := 0
	for _, v := range slice {
		if v != "" {
			result[index] = v
			index++
		}
	}

	*ptr = result
	return count
}
