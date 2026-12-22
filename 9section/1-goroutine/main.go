package main

import (
	"fmt"
	"time"
)

func sayHello(message string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Println("sayHello", message)
}

func main() {

	fmt.Println("Hello from Main() Goroutine")

	go sayHello("Hello from sayHello() Goroutine 1", time.Second)
	go sayHello("Hello from sayHello() Goroutine 2", time.Second)
	go sayHello("Hello from sayHello() Goroutine from 2 seconds", 2*time.Second)
	go sayHello("Hello from sayHello() Goroutine from 3 seconds", 3*time.Second)

	fmt.Println("Last message from Main() Goroutine")

	time.Sleep(2 * time.Second)

}
