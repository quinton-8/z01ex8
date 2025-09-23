package main

import (
	"fmt"
	"strconv"
)

func NotDecimal(dec string) string {
	if dec == "" {
		return "\n"
	}

	dot := -1
	for i := 0; i < len(dec); i++ {
		if dec[i] == '.' {
			dot = i 
			break
		}
	}

	if dot == -1 {
		return dec + "\n"
	}

	intPart := dec[:dot]
	fracPart := dec[dot+1:]

	if fracPart == "" {
		return dec + "\n"
	}
	
    if _, err := strconv.Atoi(intPart); err != nil {
		return dec + "\n"
	}
	if _, err := strconv.Atoi(fracPart); err != nil {
		return dec + "\n"
	}

	fracZeros := true
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] != '0' {
			fracZeros = false 
			break
		}
	}
	if fracZeros {
		return dec + "\n"
	}
    
	intZeros := true
	for i := 0; i < len(intPart); i++ {
		if intPart[i] != '0' {
			intZeros = false 
			break
		}
	}
	if intZeros {
		return fracPart + "\n"
	}

	return intPart + fracPart + "\n"
}

func main() {
	fmt.Print(NotDecimal("0.1"))
	fmt.Print(NotDecimal("174.2"))
	fmt.Print(NotDecimal("0.1255"))
	fmt.Print(NotDecimal("1.20525856"))
	fmt.Print(NotDecimal("-0.0f00d00"))
	fmt.Print(NotDecimal(""))
	fmt.Print(NotDecimal("-19.525856"))
	fmt.Print(NotDecimal("1952"))
}
