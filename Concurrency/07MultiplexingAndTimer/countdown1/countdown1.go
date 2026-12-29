package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Commencing countdown.")

	// This creates a channel with a goroutine that sends periodic ticks
	tick := time.Tick(1 * time.Second)
	for countdown := 10; countdown > 0; countdown-- {
		fmt.Println(countdown)
		<- tick
	}

	launch()

	// At this point, we have a goroutine leak which we ignore for now
}

func launch() {
	fmt.Println("Lift off!")
}