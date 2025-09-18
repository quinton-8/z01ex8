package main

import "os"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	for _, arg := range args {
		runes := []rune(arg)
		for i := 0; i < len(runes); i++ {
			ch := runes[i]
			if ch >= 'A' && ch <= 'Z' {
				ch = ch + 32
			}
			if (i == len(runes)-1 || runes[i+1] == ' ') && ch >= 'a' && ch <= 'z' {
				ch = ch - 32
			}
			os.Stdout.WriteString(string(ch))
		}
		os.Stdout.WriteString("\n")
	}
}
