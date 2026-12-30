package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		n := 1
		for {
			select {
			case ch <- n:
				n++
			case <-done:
				return
			}
		}
	}()
	return ch
}

func main() {
	done := make(chan struct{})
	ch := produce(done)

	for i := 0; i < 3; i++ {
		fmt.Println(<-ch)
	}

	close(done)
	for range ch {
	}
	fmt.Println("producer stopped")
}
