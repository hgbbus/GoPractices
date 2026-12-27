package main

import (
	"fmt"
	//"time"
)

func main() {
	naturals := make(chan int)
	squares := make(chan int)

	// Counter - first stage
	go func() {
		for x := 0; x < 100; x++ {
			naturals <- x
			//time.Sleep(1*time.Second)
		}
		close(naturals) // close channel after sending all values
	}()

	// Squarer - second stage
	go func() {
		for {
			// one way to detect channel closure
			x, ok := <- naturals
			if !ok {
				break
			}
			squares <- x * x
		}
		close(squares) // close channel after sending all values
	}()

	// Printer - last stage (in main routine)
	for x := range squares {
		// this other way is to use range over channel to detect closure
		fmt.Println(x)
	}

}
