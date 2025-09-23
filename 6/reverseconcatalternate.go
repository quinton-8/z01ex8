package main

import (
	"fmt"
)

func RevConcatAlternate(slice1, slice2 []int) []int {
	reverse := func(s []int) []int {
		r := make([]int, len(s))
		for i := range s {
			r[i] = s[len(s)-1-i]
		}
		return r
	}

	s1 := reverse(slice1)
	s2 := reverse(slice2)

	result := []int{}

	if len(s1) < len(s2) {
		s1, s2 = s2, s1
	}

	diff := len(s1) - len(s2)
	result = append(result, s1[:diff]...)

	for i := 0; i < len(s2); i++ {
		result = append(result, s1[diff+i], s2[i])
	}
	return result
}

func main() {
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3, 9, 8}, []int{4, 5}))
	fmt.Println(RevConcatAlternate([]int{1, 2, 3}, []int{}))
}
