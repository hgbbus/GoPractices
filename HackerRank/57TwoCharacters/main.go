package main

import (
	"fmt"
)

/*
 * Complete the 'alternate' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts STRING s as parameter.
 */

func alternate(s string) int32 {
    // the length of the string can be as long as 1000, 
	// so we should brute force all distict pairs of characters to save time
	if len(s) < 2 {
		return 0
	}

	// since all characters are lowercase letters, we have 26x26/2 = 325 pairs
	ans := int32(0)
	for i := range 25 {
		for j := i + 1; j < 26; j++ {
			c1 := byte('a' + i)
			c2 := byte('a' + j)
			// Check if the string contains only these two characters
			valid := true
			lastChar := byte(0)
			length := int32(0)
			for k := 0; k < len(s); k++ {
				if s[k] == c1 || s[k] == c2 {
					if s[k] == lastChar {
						valid = false
						break
					}
					lastChar = s[k]
					length++
				}
			}
			if valid && length > ans {
				ans = length
			}
		}
	}
	return ans
}

func main() {
	var n int32
	fmt.Scanln(&n)

	var s string
	fmt.Scanln(&s)

	result := alternate(s)
	fmt.Println(result)
}