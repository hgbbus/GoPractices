package main

import (
	"fmt"
	"time"
)

func main() {
	go spinner(100 * time.Millisecond)
	// this go routine terminates when the main routine terminates

	const n = 55
	fibN := fib(n)	// slow
	fmt.Printf("\rFibonacci(%d) = %d\n", n, fibN)
}

// go run main.go spinner.go fib.go
