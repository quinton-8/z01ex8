package main

import (
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		os.Stdout.WriteString("options: abcdefghijklmnopqrstuvwxyz\n")
		return
	}

	// Check if any argument starts with -h (h is first flag in that argument)
	for _, arg := range args {
		if len(arg) >= 2 && arg[0] == '-' && arg[1] == 'h' {
			os.Stdout.WriteString("options: abcdefghijklmnopqrstuvwxyz\n")
			return
		}
	}

	var bitmask uint32 = 0

	for _, arg := range args {
		if len(arg) < 2 || arg[0] != '-' {
			os.Stdout.WriteString("Invalid Option\n")
			return
		}
		for _, c := range arg[1:] {
			if c < 'a' || c > 'z' {
				os.Stdout.WriteString("Invalid Option\n")
				return
			}
			pos := c - 'a'
			bitmask |= 1 << pos
		}
	}

	output := ""
	for i := 3; i >= 0; i-- {
		b := byte(bitmask >> (i * 8))
		for j := 7; j >= 0; j-- {
			if (b>>j)&1 == 1 {
				output += "1"
			} else {
				output += "0"
			}
		}
		if i != 0 {
			output += " "
		}
	}
	output += "\n"

	os.Stdout.WriteString(output)
}

