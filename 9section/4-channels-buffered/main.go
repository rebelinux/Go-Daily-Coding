package main

import "fmt"

func main() {

	messages := make(chan string, 3)

	fmt.Println("Sending message to buffered channel")
	messages <- "first message"
	messages <- "second message"
	messages <- "third message"
	// messages <- "fourth message"

	for i := 0; i <= len(messages); i++ {
		fmt.Println(<-messages)

	}

}
