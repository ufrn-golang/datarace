// Demonstration of a data race condition in a Go program.
// This program illustrates a classic data race condition where two goroutines
// concurrently increment a shared global variable without proper synchronization.
// The unsynchronized access a shared global counter results in lost updates and an
// incorrect final value.

package main

import (
	"fmt"
	"sync"
	"time"
)

var counter int

func main() {
	start := time.Now()
	var wg sync.WaitGroup

	for g := 0; g < 2; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100000; i++ {
				counter++
			}
		}()
	}
	wg.Wait()
	duration := time.Since(start)

	fmt.Println("counter =", counter, "(expected 200000)")
	fmt.Printf("execution time = %v\n", duration)
}
