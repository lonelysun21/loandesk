package main

import "fmt"

func show(ids chan int, step string) {
	fmt.Printf("%-14s len=%d cap=%d\n", step, len(ids), cap(ids))
}

func main() {
	ids := make(chan int, 2)
	show(ids, "make")

	ids <- 42
	show(ids, "send 42")

	ids <- 7
	show(ids, "send 7")

	v := <-ids
	fmt.Printf("receive %d\n", v)
	show(ids, "after receive")

	ids <- 0
	show(ids, "send 0")

	close(ids)
	for v := range ids {
		fmt.Printf("range %d\n", v)
	}
	show(ids, "drained")
}
