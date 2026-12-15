package main

import (
	"fmt"
)

/*
 * Complete the 'strangeCounter' function below.
 *
 * The function is expected to return a LONG_INTEGER.
 * The function accepts LONG_INTEGER t as parameter.
 */

func strangeCounter(t int64) int64 {
	var cycle int64 = 3
	for t > cycle {
		t -= cycle
		cycle *= 2
	}
	return cycle - t + 1
}

func main() {
	var t int64
	fmt.Scanln(&t)
	result := strangeCounter(t)

	fmt.Println(result)
}
