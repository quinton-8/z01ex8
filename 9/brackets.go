package main

import (
	"os"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	args := os.Args[1:]
	for _, arg := range args {
		if isCorrectlyBracketed(arg) {
			os.Stdout.WriteString("OK\n")
		} else {
			os.Stdout.WriteString("Error\n")
		}
	}
}

func isCorrectlyBracketed(s string) bool {
	stack := []rune{}

	for _, r := range s {
		if r == '(' || r == '{' || r == '[' {
			stack = append(stack, r)
		} else if r == ')' || r == '}' || r == ']' {
			if len(stack) == 0 {
				return false
			}

			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if r == ')' && top != '(' || r == '}' && top != '{' || r == ']' && top != '[' {
				return false
			}
		}
	}
	if len(stack) == 0 {
		return true
	}
	return false
}
