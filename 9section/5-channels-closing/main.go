package main

import (
	"fmt"
	"sync"
)

/*
 1. Add outside of the goroutine
 2. You must decrease the counter by calling wg.Done inside the goroutine
 3. Do not forget to call wg.Wait()
 4. Always pass a reference/pointer of the wait group variable instead of a copy
*/

func main() {

	job := make(chan int, 5)
	var wg sync.WaitGroup

	// 1. Add outside of the goroutine
	wg.Add(1)

	//  4. Always pass a reference/pointer of the wait group variable instead of a copy
	go func(wg *sync.WaitGroup) {
		// 2. You must decrease the counter by calling wg.Done inside the goroutine
		defer wg.Done()
		for {
			r, ok := <-job
			if ok {
				fmt.Println("Got this messages", r)
			} else {
				fmt.Println("Channel closed")
				return
			}
		}
	}(&wg)

	fmt.Println("Sending to channel")

	for i := 0; i < 3; i++ {
		job <- i
		fmt.Println("Sending ", i)
	}

	close(job)

	// 3. Do not forget to call wg.Wait()
	wg.Wait()

}
