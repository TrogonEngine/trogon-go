// Run until the benchmark shuts down, with a time limit if it exits early.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func main() {
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n < 1 || n > runtime.NumCPU() {
		panic("invalid worker count")
	}
	runtime.GOMAXPROCS(n)
	fmt.Println("workers", n)
	stop := make(chan struct{})
	done := make(chan uint64, n)
	for i := range n {
		go func(x uint64) {
			for {
				select {
				case <-stop:
					done <- x
					return
				default:
					for range 65536 {
						x = x*1664525 + 1013904223
					}
				}
			}
		}(uint64(i))
	}
	time.Sleep(35 * time.Second)
	close(stop)
	for range n {
		fmt.Println(<-done)
	}
}
