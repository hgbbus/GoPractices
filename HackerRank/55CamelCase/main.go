package main

import (
	"fmt"
)

/*
 * Complete the 'camelcase' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts STRING s as parameter.
 */

func camelcase(s string) int32 {
    // Write your code here
	count := int32(1) // Start with 1 for the first word
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			count++
		}
	}
	return count
}

func main() {
	var s string
	fmt.Scanln(&s)
	fmt.Println(camelcase(s))
}