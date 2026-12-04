package main

import "fmt"

/*
 * Complete the 'stones' function below.
 *
 * The function is expected to return an INTEGER_ARRAY.
 * The function accepts following parameters:
 *  1. INTEGER n
 *  2. INTEGER a
 *  3. INTEGER b
 */

// Solution 1
/*
func stones(n int32, a int32, b int32) []int32 {
	if a < b {
		a, b = b, a
	}

	var result []int32
	for i := range n {
		result = append(result, a*i+b*(n-1-i))
		if a == b {
			break
		}
	}
	return result
}
*/

// Solution 2
func stones(n int32, a int32, b int32) []int32 {
	if n <= 0 {
		return nil
	}
	if a > b {
		a, b = b, a
	}

	var result []int32
	value := (n - 1) * a
	for i := range n {
		result = append(result, value)
		if a == b {
			break
		}
		if i < n-1 {
			value += b - a
		}
	}
	return result
}

func main() {
	// first line contains the number of test cases
	var t int
	fmt.Scanln(&t)

	for range t {
		var n, a, b int32
		fmt.Scanln(&n)
		fmt.Scanln(&a)
		fmt.Scanln(&b)

		result := stones(n, a, b)
		for _, v := range result {
			fmt.Printf("%d ", v)
		}
		fmt.Println()
	}
}
