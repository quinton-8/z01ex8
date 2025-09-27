package main

import "fmt"

func WeAreUnique(str1, str2 string) int {
	if str1 == "" && str2 == "" {
		return -1
	}
	unique := make(map[rune]bool)
	common := make(map[rune]bool)

	for _, ch := range str1 {
		unique[ch] = true
	}
	for _, ch := range str2 {
		if unique[ch] {
			common[ch] = true
		} else {
			unique[ch] = true
		}
	}

	for ch := range common {
		delete(unique, ch)
	}

	return len(unique)
}

func main() {
	fmt.Println(WeAreUnique("foo", "boo"))
	fmt.Println(WeAreUnique("", ""))
	fmt.Println(WeAreUnique("abc", "def"))
}
