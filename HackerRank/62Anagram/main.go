package main

import (
	"fmt"
)

/*
 * Complete the 'anagram' function below.
 *
 * The function is expected to return an INTEGER.
 * The function accepts STRING s as parameter.
 */

func anagram(s string) int32 {
	n := len(s)
	if n%2 != 0 {
		return -1
	}

	mid := n / 2
	var counts [26]int
	for i := range mid {
		counts[s[i]-'a']++
	}
	for i := mid; i < n; i++ {
		counts[s[i]-'a']--
	}

	diff := 0
	for _, count := range counts {
		if count > 0 {
			diff += count
		}
	}

	return int32(diff)
}

func main() {
	var q int
	fmt.Scanln(&q)
	for i := 0; i < q; i++ {
		var s string
		fmt.Scanln(&s)
		fmt.Println(anagram(s))
	}
}
