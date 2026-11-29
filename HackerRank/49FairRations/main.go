package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'fairRations' function below.
 *
 * The function is expected to return a STRING.
 * The function accepts INTEGER_ARRAY B as parameter.
 */

func fairRations(B []int32) string {
    // Write your code here
	total := 0
	for i := 0; i < len(B)-1; i++ {
		if B[i] & 1 != 0 {
			B[i]++
			B[i+1]++
			total += 2
		}
	}

	if B[len(B)-1] & 1 != 0 {
		return "NO"
	} else {
		return strconv.Itoa(total)
	}
}


func main() {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	toks := strings.Fields(strings.TrimSpace(line))
	n, _ := strconv.Atoi(toks[0])

	line, _ = reader.ReadString('\n')
	toks = strings.Fields(strings.TrimSpace(line))
	var B []int32 = make([]int32, n)
	for i := range B {
		b, _ := strconv.Atoi(toks[i])
		B[i] = int32(b)
	}

	result := fairRations(B)

	fmt.Println(result)
}