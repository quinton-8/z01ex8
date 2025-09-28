package main 

import(
	"os"
	"strconv"
)

func splitBySpace(s string) []string {
	token := []string{}
	current := ""
	for _, r := range s {
		if r == ' ' || r == '\n' || r == '\t' {
			if current != "" {
				token = append(token, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		token = append(token, current)
	}
	return token
}

func main() {
	if len(os.Args) != 2 {
		os.Stdout.WriteString("Error\n")
		return
	}

	expr := os.Args[1]
	tokens := splitBySpace(expr)
	if len(tokens) == 0 {
		os.Stdout.WriteString("Error\n")
		return
	}

	stack := []int{}

	for _, tok := range tokens {
		if num, err := strconv.Atoi(tok); err == nil {
			stack = append(stack, num)
			continue
		}

		if tok != "+" && tok != "-" && tok != "*" && tok != "/" && tok != "%" {
			os.Stdout.WriteString("Error\n")
			return
		}

		if len(stack) < 2 {
			os.Stdout.WriteString("Error\n")
			return
		}
		b := stack[len(stack)-1]
		a := stack[len(stack)-2]
		stack = stack[:len(stack)-2]

		result := 0
		switch tok {
		case "+":
			result = a + b 
		case "-":
			result = a - b 
		case "*":
			result = a * b 
		case "/":
			if b == 0 {
				os.Stdout.WriteString("Error\n")
				return
			}
			result = a / b
		case "%":
			if b == 0 {
				os.Stdout.WriteString("Error\n")
				return
			}
			result = a % b
		}

		stack = append(stack, result)
	}

	if len(stack) != 1 {
		os.Stdout.WriteString("Error\n")
		return
	}

	os.Stdout.WriteString(strconv.Itoa(stack[0]) + "\n")
}
