package main

import (
	"fmt"
)

func FifthAndSkip(str string) string {
	if str == "" {
		return "\n"
	}

	chars := []rune{}
	for _, r := range str {
		if r != ' ' {
			chars = append(chars, r)
		}
	}

	if len(chars) < 5 {
		return "Invalid Input\n"
	}

	result := []rune{}
	count := 0

	for i := 0; i < len(chars); i++ {
		count++
		result = append(result, chars[i])

		if count == 5 {
			result = append(result, ' ')
			if i+1 < len(chars) {
				i++
			}
			count = 0
		}
	}

	return string(result) + "\n"
}

func main() {
	fmt.Print(FifthAndSkip("abcdefghijklmnopqrstuwxyz"))
	fmt.Print(FifthAndSkip("This is a short sentence"))
	fmt.Print(FifthAndSkip("1234"))
}
