package main

import (
	"fmt"
	"sync"
)

func unsafeCount() int {
	var wg sync.WaitGroup
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				n++
			}
		})
	}
	wg.Wait()
	return n
}

func withMutex() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	results := make(chan int, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			local := 0
			for range 10000 {
				local++
			}
			results <- local
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0
	for v := range results {
		total += v
	}
	return total
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
