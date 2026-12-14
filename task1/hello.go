package main

import (
	"fmt"
	"strings"
)

// Factorize returns the prime factorization of n.
func Factorize(n int) string {
	if n == 1 {
		return "1 has no prime factors"
	}

	if n <= 0 {
		return "invalid input"
	}

	var result strings.Builder

	for p := 2; p*p <= n; p++ {
		count := 0

		for n%p == 0 {
			count++
			n /= p
		}

		if count > 0 {
			if result.Len() > 0 {
				result.WriteString(" * ")
			}

			if count == 1 {
				fmt.Fprintf(&result, "%d", p)
			} else {
				fmt.Fprintf(&result, "%d^%d", p, count)
			}
		}
	}

	if n > 1 {
		if result.Len() > 0 {
			result.WriteString(" * ")
		}
		fmt.Fprintf(&result, "%d", n)
	}

	return result.String()
}

// IsPerfect checks whether n equals the sum of its proper divisors.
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

// intPower calculates integer powers without math.Pow.
func intPower(base, exp int) int {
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

	temp := n
	digits := 0

	if temp == 0 {
		digits = 1
	}

	for temp > 0 {
		digits++
		temp /= 10
	}

	temp = n
	sum := 0

	for temp > 0 {
		digit := temp % 10
		sum += intPower(digit, digits)
		temp /= 10
	}

	return sum == n
}

func main() {
	fmt.Println("Factorization:")

	numbers := []int{360, 97, 1001, 1024, 1}

	for _, n := range numbers {
		fmt.Printf("%d = %s\n", n, Factorize(n))
	}

	fmt.Print("\nPerfect numbers up to 10000: ")

	for i := 1; i <= 10000; i++ {
		if IsPerfect(i) {
			fmt.Printf("%d ", i)
		}
	}

	fmt.Print("\nArmstrong numbers up to 10000: ")

	for i := 1; i <= 10000; i++ {
		if IsArmstrong(i) {
			fmt.Printf("%d ", i)
		}
	}

	fmt.Println()
}