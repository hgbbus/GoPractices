package main

import (
	"fmt"
)

/*
 * Complete the 'superReducedString' function below.
 *
 * The function is expected to return a STRING.
 * The function accepts STRING s as parameter.
 */

func superReducedString(s string) string {
    stack := make([]byte, 0, len(s))
	for _, c := range s {
		if len(stack) > 0 && stack[len(stack)-1] == byte(c) {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, byte(c))
		}
	}

	if len(stack) == 0 {
		return "Empty String"
	}
	return string(stack)
}

func main() {
	var s string
	fmt.Scanln(&s)
	fmt.Println(superReducedString(s))
}