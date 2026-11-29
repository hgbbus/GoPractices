package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'cavityMap' function below.
 *
 * The function is expected to return a STRING_ARRAY.
 * The function accepts STRING_ARRAY grid as parameter.
 */

func cavityMap(grid []string) []string {
	rows := len(grid)
	cols := len(grid[0])
	result := make([]string, rows)

	for i := 0; i < rows; i++ {
		result[i] = grid[i]
	}

	for i := 1; i < rows-1; i++ {
		for j := 1; j < cols-1; j++ {
			current := grid[i][j]
			if current > grid[i-1][j] && current > grid[i+1][j] &&
				current > grid[i][j-1] && current > grid[i][j+1] {
				result[i] = result[i][:j] + "X" + result[i][j+1:]
			}
		}
	}

	return result
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	toks := strings.Fields(strings.TrimSpace(line))
	n, _ := strconv.Atoi(toks[0])

	var grid []string = make([]string, n)
	for i := range grid {
		line, _ = reader.ReadString('\n')
		grid[i] = strings.TrimSpace(line)
	}

	result := cavityMap(grid)

	fmt.Println(strings.Join(result, "\n"))
}