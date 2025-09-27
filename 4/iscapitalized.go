package main

import (
	"fmt"
)

func IsCapitalized(s string) bool {
	if len(s) == 0 {
		return false
	}
	
	inWord := false
	for _, r := range s {
		isWhiteSpace := r == ' ' || r == '\t' || r == '\n' || r == '\r'

		if isWhiteSpace {
			inWord = false
		} else {
			if !inWord {
				// isUpper := r >= 'A' && r <= 'Z'
				isLower := r >= 'a' && r <= 'z'
				if isLower {
					return false
				}
				inWord = true
			}
		}
		/*if i == len(s)-1 && isWhiteSpace && inWord {
			r = []rune(s)[i]
			//isUpper := r >= 'A' && r <= 'Z'
			isLower := r >= 'a' && r <= 'z'
			if isLower {
				return false
			}
		}*/
	}
	return true
}

func main() {
	fmt.Println(IsCapitalized("Hello! How are you?"))
	fmt.Println(IsCapitalized("Hello How Are You"))
	fmt.Println(IsCapitalized("Whats 4this 100K?"))
	fmt.Println(IsCapitalized("Whatsthis4"))
	fmt.Println(IsCapitalized("!!!!Whatsthis4"))
	fmt.Println(IsCapitalized(""))
}
