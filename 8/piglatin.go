package main

import "os"

func main() {
	if len(os.Args) != 2 {
		return
	}

	arg := os.Args[1]
	result := ""
	for i, r := range arg {
		if r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U' {
			result += arg[i:] + arg[:i] + "ay"
			os.Stdout.WriteString(result+"\n")
			return
		}
	}
	os.Stdout.WriteString("No vowels\n")
}
