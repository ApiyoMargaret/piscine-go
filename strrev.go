package piscine

func StrRev(s string) string {
	runes := []rune(s)
	length := len(runes)
	for i := 0; i < length/2; i++ {
		j := length - 1 - i
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
