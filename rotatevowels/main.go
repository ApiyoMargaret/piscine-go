package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		z01.PrintRune('\n')
		return
	}

	args := os.Args[1:]
	vowels := []rune{}
	positions := []int{}

	for i, arg := range args {
		for j, ch := range arg {
			if isVowel(ch) {
				vowels = append(vowels, ch)
				positions = append(positions, i*10000+j)
			}
		}
	}

	if len(vowels) == 0 {
		for i, arg := range args {
			printString(arg)
			if i < len(args)-1 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
		return
	}

	for k := 0; k < len(vowels)/2; k++ {
		vowels[k], vowels[len(vowels)-1-k] = vowels[len(vowels)-1-k], vowels[k]
	}

	result := make([]string, len(args))
	for i, arg := range args {
		result[i] = arg
	}

	for idx, pos := range positions {
		i := pos / 10000
		j := pos % 10000
		runes := []rune(result[i])
		runes[j] = vowels[idx]
		result[i] = string(runes)
	}

	for i, arg := range result {
		printString(arg)
		if i < len(result)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}

func isVowel(ch rune) bool {
	vowels := "aeiouAEIOU"
	for _, v := range vowels {
		if ch == v {
			return true
		}
	}
	return false
}

func printString(s string) {
	for _, ch := range s {
		z01.PrintRune(ch)
	}
}
