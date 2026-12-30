package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() { ids <- 42 }()
	fmt.Println(<-ids)

	snapshot := []int{42, 7, 0, 18, 23, 51}
	line := make(chan int)
	go func() {
		for _, id := range snapshot {
			line <- id
		}
	}()

	received := make([]any, 0, len(snapshot))
	for range snapshot {
		received = append(received, <-line)
	}
	fmt.Println(received...)
}
