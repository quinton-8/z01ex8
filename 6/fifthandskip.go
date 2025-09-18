package main

func FifthAndSkip(str string) string {
	if str == "" {
		return "\n"
	}

	// filter spaces
	chars := []rune{}
	for _, r := range str {
		if r != ' ' {
			chars = append(chars, r)
		}
	}

	if len(chars) < 5 {
		return "Invalid Input\n"
	}

	result := []rune{}
	count := 0

	for i := 0; i < len(chars); i++ {
		count++
		// add character
		result = append(result, chars[i])

		// if 5 chars collected
		if count == 5 {
			// add space
			result = append(result, ' ')
			// skip the 6th char if available
			if i+1 < len(chars) {
				i++ // skip
			}
			count = 0
		}
	}

	return string(result) + "\n"
}
