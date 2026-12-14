package main

import (
	"fmt"
)

// Factorize returns prime factors of n.
func Factorize(n int) string {
	if n < 2 {
		return "1 has no prime factors"
	}

	result := ""

	for p := 2; p*p <= n; p++ {
		for n%p == 0 {
			if result != "" {
				result += " * "
			}

			result += fmt.Sprint(p)
			n /= p
		}
	}

	if n > 1 {
		if result != "" {
			result += " * "
		}
		result += fmt.Sprint(n)
	}

	return result
}

// IsPerfect checks whether n is a perfect number.
func IsPerfect(n int) bool {
	if n <= 1 {
		return false
	}

	sum := 1

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			sum += i

			if i != n/i {
				sum += n / i
			}
		}
	}

	return sum == n
}

// integerPower calculates base raised to exp.
func integerPower(base, exp int) int {
	result := 1

	for i := 0; i < exp; i++ {
		result *= base
	}

	return result
}

// IsArmstrong checks whether n is an Armstrong number.
func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}

	if n == 0 {
		return true
	}

	temp := n
	digits := 0

	for temp > 0 {
		digits++
		temp /= 10
	}

	temp = n
	sum := 0

	for temp > 0 {
		digit := temp % 10
		sum += integerPower(digit, digits)
		temp /= 10
	}

	return sum == n
}

func main() {
	// Factorization demonstration
	numbers := []int{360, 97, 1001, 1024, 1}

	for _, n := range numbers {
		fmt.Printf("%d = %s\n", n, Factorize(n))
	}

	// Perfect numbers
	fmt.Print("\nPerfect numbers up to 10000: ")

	for i := 1; i <= 10000; i++ {
		if IsPerfect(i) {
			fmt.Print(i, " ")
		}
	}

	// Armstrong numbers
	fmt.Print("\nArmstrong numbers up to 10000: ")

	for i := 1; i <= 10000; i++ {
		if IsArmstrong(i) {
			fmt.Print(i, " ")
		}
	}

	fmt.Println()
}
