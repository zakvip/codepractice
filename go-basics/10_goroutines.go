package main

import (
	"fmt"
	"sync"
	"time"
)

// Goroutine: lightweight thread, started with "go"
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // signal completion when function returns
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Millisecond * 100) // simulate work
	fmt.Printf("Worker %d done\n", id)
}

// Channel: typed pipe for communicating between goroutines
func produce(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		ch <- i // send value
	}
	close(ch) // signal no more values
}

func main() {
	// --- WaitGroup: wait for goroutines to finish ---
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("All workers done")

	// --- Channel ---
	ch := make(chan int)
	go produce(ch)

	for val := range ch { // receive until channel closed
		fmt.Println("Received:", val)
	}

	// --- Buffered channel ---
	bch := make(chan string, 3)
	bch <- "a"
	bch <- "b"
	bch <- "c"
	fmt.Println(<-bch, <-bch, <-bch)

	// --- Select: wait on multiple channels ---
	c1 := make(chan string)
	c2 := make(chan string)
	go func() { c1 <- "from c1" }()
	go func() { c2 <- "from c2" }()

	for i := 0; i < 2; i++ {
		select {
		case msg := <-c1:
			fmt.Println(msg)
		case msg := <-c2:
			fmt.Println(msg)
		}
	}
}
