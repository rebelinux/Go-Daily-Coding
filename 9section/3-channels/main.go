package main

import (
	"fmt"
	"time"
)

func main() {

	messages := make(chan string)

	go func() {
		fmt.Println("Sending a message to messages channel")
		messages <- "Hello from messages channel"
	}()

	fmt.Println("About to get a messages from channel")
	time.Sleep(1 * time.Second)

	fmt.Println(<-messages)
}
