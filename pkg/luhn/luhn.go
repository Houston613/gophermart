// Package luhn provides utilities for validating numbers using the Luhn algorithm.
//
// The Luhn algorithm, also known as the "modulus 10" algorithm, is a simple checksum formula
// used to validate a variety of identification numbers, such as credit card numbers,
// IMEI numbers, and National Provider Identifier numbers in the US.
//
// How it works:
// 1. Starting from the rightmost digit (the check digit) and moving left, double the value of every second digit.
// 2. If doubling a digit results in a number greater than 9, subtract 9 from it (or add the two digits together).
// 3. Sum all the digits.
// 4. If the total modulo 10 is equal to 0, then the number is valid.

//не является частью  internal
package luhn

// Valid checks if the given string is a valid number according to the Luhn algorithm.
func Valid(number string) bool {
	sum := 0
	parity := len(number) % 2
	for i, r := range number {
		if r < '0' || r > '9' {
			return false
		}
		digit := int(r - '0')
		if i%2 == parity {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}
	return sum%10 == 0
}
