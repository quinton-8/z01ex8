package main

import (
	"os"
	"strconv"
)

type roman struct {
	value int
	symb string
	calc string
}

var romans = []roman{
	{1000, "M", "M"},
	{900, "CM", "(M-C)"},
	{500, "D", "D"},
	{400, "CD", "(D-C)"},
	{100, "C", "C"},
	{90, "XC", "(C-X)"},
	{50, "L", "L"},
	{40, "XL", "(L-X)"},
	{10, "X", "X"},
	{9, "IX", "(X-I)"},
	{5, "V", "V"},
	{4, "IV", "(V-I)"},
	{1, "I", "I"},
}

func toRoman(n int) (string, string) {
	result := ""
	calc := ""
	for _, r := range romans {
		for n >= r.value {
			n -= r.value
			if result != "" {
				calc += "+"
			}
			result += r.symb 
			calc += r.calc
		}
	}
	return calc, result
}

func main() {
	if len(os.Args) != 2 {
		return
	}

	numStr := os.Args[1]
	n, err := strconv.Atoi(numStr)
	if err != nil || n <= 0 || n >= 4000 {
		os.Stdout.WriteString("ERROR: cannot convert to roman digit")
		return
	}

	calc, roman := toRoman(n)
	os.Stdout.WriteString(calc + "\n")
	os.Stdout.WriteString(roman + "\n")
}
