package main

import "os"

func main() {
	arg := os.Args[1]
	if len(os.Args) != 2 || arg == "" {
		os.Stdout.WriteString("0\n")
		return
	}
	n := Atoi(arg)
	if n == 0 {
		os.Stdout.WriteString("0\n")
		return
	}
	sum := 0
	for n > 0 {
		if IsPrime(n) {
			sum += n
		}
		n--
	}
	os.Stdout.WriteString(Itoa(sum) + "\n")
}

func Atoi(s string) int {
	num := 0
	for _, char := range s {
		if char > '9' || char < '0' {
			return 0
		}
		num = num*10 + int(char-'0')
	}
	return num
}

func IsPrime(n int) bool {
	if n == 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func Itoa(n int) string {
	s := ""
	for n > 0 {
		s = string(rune(n%10)+'0') + s
		n /= 10
	}
	return s
}
