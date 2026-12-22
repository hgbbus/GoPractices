package main

import (
	"fmt"
	"strings"
)

const (
	numbers = "0123456789"
	lower_case = "abcdefghijklmnopqrstuvwxyz"
	upper_case = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	special_characters = "!@#$%^&*()-+"
)

/*
 * Complete the 'minimumNumber' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts following parameters:
 *  1. INTEGER n
 *  2. STRING password
 */

func minimumNumber(n int32, password string) int32 {
    // Return the minimum number of characters to make the password strong

	upper := 1
	lower := 1
	digit := 1
	special := 1
	for _, c := range password {
		if strings.ContainsRune(upper_case, c) {
			upper = 0
		}
		if strings.ContainsRune(lower_case, c) {
			lower = 0
		}
		if strings.ContainsRune(numbers, c) {
			digit = 0
		}
		if strings.ContainsRune(special_characters, c) {
			special = 0
		}
	}

	return max(6-n, int32(upper+lower+digit+special))
}

func main() {
	var n int32
	fmt.Scanln(&n)

	var password string
	fmt.Scanln(&password)

	result := minimumNumber(n, password)
	fmt.Println(result)
}