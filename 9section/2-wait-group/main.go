package main

import (
	"fmt"
	"sync"
	"time"
)

func sayHello(message string, delay time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(delay)
	fmt.Println("sayHello", message)
}

func main() {
	/*
	 1. Add outside of the goroutine
	 2. You must decrease the counter by calling wg.Done inside the goroutine
	 3. Do not forget to call wg.Wait()
	 4. Always pass a reference/pointer of the wait group variable instead of a copy
	*/
	var wg sync.WaitGroup

	wg.Add(4)

	fmt.Println("Hello from Main() Goroutine")

	go sayHello("Hello from sayHello() Goroutine 1", time.Second, &wg)
	go sayHello("Hello from sayHello() Goroutine 2", time.Second, &wg)
	go sayHello("Hello from sayHello() Goroutine from 2 seconds", 2*time.Second, &wg)
	go sayHello("Hello from sayHello() Goroutine from 3 seconds", 3*time.Second, &wg)

	fmt.Println("Last message from Main() Goroutine")

	wg.Wait()

}
