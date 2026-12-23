package main

import (
	"slices"
	"fmt"
)

/*
 * Complete the 'weightedUniformStrings' function below.
 *
 * The function is expected to return a STRING_ARRAY.
 * The function accepts following parameters:
 *  1. STRING s
 *  2. INTEGER_ARRAY queries
 */

func weightedUniformStrings(s string, queries []int32) []string {
    var ans []string

	// calculate the weights
	weights := make([]int32, len(s))
	var w int32
	for i := 0; i<len(s); i++ {
		if i == 0 || s[i] != s[i-1] {
			w = int32(s[i] - 'a' + 1)
		} else {
			w += int32(s[i] - 'a' + 1)
		}
		weights = append(weights, w)
	}

	// sort first
	slices.Sort(weights)

	for _, q := range queries {
		_, found := slices.BinarySearch(weights, q)
		if found {
			ans = append(ans, "Yes")
		} else {
			ans = append(ans, "No")
		}
	}

	return ans
}

func main() {
	var s string
	fmt.Scanln(&s)

	var q int
	fmt.Scanln(&q)

	queries := make([]int32, q)
	for i := 0; i < q; i++ {
		fmt.Scanln(&queries[i])
	}

	result := weightedUniformStrings(s, queries)

	for _, res := range result {
		fmt.Println(res)
	}
}