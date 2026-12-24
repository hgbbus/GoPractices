package main

import (
	"fmt"
)

/*
 * Complete the 'funnyString' function below.
 *
 * The function is expected to return a STRING.
 * The function accepts STRING s as parameter.
 */

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func funnyString(s string) string {
    // Write your code here
	n := len(s)
	if n <= 1 {
		return "Not Funny"
	}

	i := 0
	j := n-1
	for i < j {
		if abs(int(s[i])-int(s[i+1])) != abs(int(s[j-1])-int(s[j])) {
			return "Not Funny"
		}

		i++
		j--
	}

	return "Funny"
}

func main() {
	var q int
	fmt.Scanln(&q)
	for i := 0; i < q; i++ {
		var s string
		fmt.Scanln(&s)
		fmt.Println(funnyString(s))
	}
}
