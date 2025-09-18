package main

import (
	"strconv"
	"strings"
)

func NotDecimal(dec string) string {
	// empty input
	if dec == "" {
		return "\n"
	}

	// check if valid float
	if _, err := strconv.ParseFloat(dec, 64); err != nil {
		return dec + "\n"
	}

	// no decimal point
	if !strings.Contains(dec, ".") {
		return dec + "\n"
	}

	// split into integer and decimal parts
	parts := strings.Split(dec, ".")
	intPart, fracPart := parts[0], parts[1]

	// if fractional part is only zeros
	if allZeros(fracPart) {
		return intPart + "\n"
	}

	// otherwise remove the dot (int + frac)
	return intPart + fracPart + "\n"
}

// helper: check if string has only zeros
func allZeros(s string) bool {
	for _, r := range s {
		if r != '0' {
			return false
		}
	}
	return true
}
