package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func max(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

// Complete the flatlandSpaceStations function below.
func flatlandSpaceStations(n int32, c []int32) int32 {
	slices.Sort(c)

	m := len(c)
	ans := int32(0)
	for i := 0; i < m-1; i++ {
		v := (c[i+1] - c[i]) / 2
		ans = max(ans, v)
		// fmt.Println(ans)
	}

	// take care of two boundary cases
	if c[0] > 0 {
		ans = max(ans, c[0])
	}
	if c[m-1] < n-1 {
		ans = max(ans, n-1-c[m-1])
	}

	return ans
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// first line read n and m
	line, _ := reader.ReadString('\n')
	toks := strings.Fields(strings.TrimSpace(line))
	n, _ := strconv.Atoi(toks[0])
	m, _ := strconv.Atoi(toks[1])

	// second line contains m numbers
	var stations []int32 = make([]int32, m)
	line, _ = reader.ReadString('\n')
	toks = strings.Fields(strings.TrimSpace(line))
	for i := range m {
		st, _ := strconv.Atoi(toks[i])
		stations[i] = int32(st)
	}

	fmt.Println(flatlandSpaceStations(int32(n), stations))
}
