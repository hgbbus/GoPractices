package main

import (
	"fmt"
)

/*
 * Complete the 'palindromeIndex' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts STRING s as parameter.
 */

func palindromeIndex(s string) int32 {
    // Write your code here
	n := len(s)
	if n <= 1 {
		return -1
	}

	i := 0
	j := n - 1
	for i < j {
		if s[i] != s[j] {
			// Try removing the character at i
			if isPalindrome(s, i+1, j) {
				return int32(i)
			}
			// Try removing the character at j
			if isPalindrome(s, i, j-1) {
				return int32(j)
			}
			return -1
		}
		i++
		j--
	}

	return -1
}

func isPalindrome(s string, start, end int) bool {
	for start < end {
		if s[start] != s[end] {
			return false
		}
		start++
		end--
	}
	return true
}

func main() {
	var q int
	fmt.Scanln(&q)
	for i := 0; i < q; i++ {
		var s string
		fmt.Scanln(&s)
		fmt.Println(palindromeIndex(s))
	}
}