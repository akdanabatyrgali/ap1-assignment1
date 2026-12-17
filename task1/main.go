package main

import (
	"fmt"
	"strings"
)

func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}
	original := n
	factors := []string{}

	for p := 2; p*p <= n; p++ {
		k := 0
		for n%p == 0 {
			n /= p
			k++
		}
		if k == 1 {
			factors = append(factors, fmt.Sprint(p))
		} else if k > 1 {
			factors = append(factors, fmt.Sprintf("%d^%d", p, k))
		}
	}
	if n > 1 {
		factors = append(factors, fmt.Sprint(n))
	}
	return fmt.Sprintf("%d = %s", original, strings.Join(factors, " * "))
}

func IsPerfect(n int) bool {
	if n < 2 {
		return false
	}
	sum := 1
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			sum += d
			if d != n/d {
				sum += n / d
			}
		}
	}
	return sum == n
}

func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}
	digits, sum := 0, 0
	for t := n; t > 0; t /= 10 {
		digits++
	}
	for t := n; t > 0; t /= 10 {
		power := 1
		for i := 0; i < digits; i++ {
			power *= t % 10
		}
		sum += power
	}
	return sum == n
}

func main() {
	for _, n := range []int{360, 97, 1001, 1024, 1} {
		fmt.Println(Factorize(n))
	}
	fmt.Print("Perfect numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsPerfect(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Print("\nArmstrong numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsArmstrong(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
}
