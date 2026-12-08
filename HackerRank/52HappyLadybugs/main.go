package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'happyLadybugs' function below.
 *
 * The function is expected to return a STRING.
 * The function accepts STRING b as parameter.
 */

func happyLadybugs(b string) string {
	var counts [256]int
	hasEmpty := false
	for i := 0; i < len(b); i++ {
		if b[i] == '_' {
			hasEmpty = true
		} else {
			counts[b[i]]++
		}
	}

	for _, count := range counts {
		if count == 1 {
			return "NO"
		}
	}
	if hasEmpty {
		return "YES"
	}

	for i := 0; i < len(b); i++ {
		if (i == 0 || b[i] != b[i-1]) && (i == len(b)-1 || b[i] != b[i+1]) {
			return "NO"
		}
	}
	return "YES"
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	toks := strings.Fields(strings.TrimSpace(line))
	g, _ := strconv.Atoi(toks[0])

	for range g {
		reader.ReadString('\n')
		//n, _ := strconv.Atoi(strings.TrimSpace(line))

		line, _ = reader.ReadString('\n')
		b := strings.TrimSpace(line)

		result := happyLadybugs(b)

		fmt.Println(result)
	}
}
