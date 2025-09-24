package main

import "os"

func main() {
	if len(os.Args) != 2 {
		return
	}

	arg := os.Args[1]
	result := ""
	start := 0
	for i, r := range arg {
		start++
		if r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U' {
			result += arg[i:] + arg[:start-1] + "ay"
			os.Stdout.WriteString(result+"\n")
			return
		}
	}
	os.Stdout.WriteString("No vowels\n")
}
