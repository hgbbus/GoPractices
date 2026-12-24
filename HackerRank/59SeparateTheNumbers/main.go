package main

import (
	"fmt"
	"strconv"
	"strings"
)

/*
 * Complete the 'separateNumbers' function below.
 *
 * The function accepts STRING s as parameter.
 */

func separateNumbers(s string) {
    n := len(s)

	if n <= 1 || s[0] == '0' {
		fmt.Println("NO")
		return
	}

	for i := 1; i <= n/2; i++ {	
		// i is the length of first number string
		first, err := strconv.Atoi(s[:i])
		if err != nil {
			fmt.Println("NO")
			return
		}

		next := first + 1
		pos := i
		for pos < n {
			expected := strconv.Itoa(next)
			if !strings.HasPrefix(s[pos:], expected) {
				break
			}
			pos += len(expected)
			next += 1
		}

		if pos == n {
			fmt.Println("YES", first)
			return
		}
	}

	fmt.Println("NO")
}

func main() {
	var q int
	fmt.Scanln(&q)
	
	for i := 0; i < q; i++ {
		var s string
		fmt.Scanln(&s)
		separateNumbers(s)
	}
}
