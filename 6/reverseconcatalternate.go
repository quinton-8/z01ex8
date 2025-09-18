package main

func RevConcatAlternate(slice1, slice2 []int) []int {
	// reverse helper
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
	i, j := 0, 0

	// determine which slice to start with
	useFirst := false
	if len(s1) >= len(s2) {
		useFirst = true
	}

	for i < len(s1) || j < len(s2) {
		if useFirst {
			if i < len(s1) {
				result = append(result, s1[i])
				i++
			}
		} else {
			if j < len(s2) {
				result = append(result, s2[j])
				j++
			}
		}

		// alternate turn, but if one slice is finished,
		// continue with the other
		if i < len(s1) && j < len(s2) {
			useFirst = !useFirst
		} else if i < len(s1) && j >= len(s2) {
			useFirst = true
		} else if j < len(s2) && i >= len(s1) {
			useFirst = false
		}
	}

	return result
}
