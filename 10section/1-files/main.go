package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

func main() {
	// Write the file
	// fileName := "./10section/1-files/writefile.txt"
	fileName := filepath.Join("10section", "1-files", "writefile.txt")
	data := "Welcome to the NeverLand!"
	err := os.WriteFile(fileName, []byte(data), 0664)
	if err != nil {
		log.Fatal(err)
	}

	// Read the file
	readFile, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(readFile))

	// Open and Write to the file
	fileName2 := filepath.Join("10section", "1-files", "writefile2.txt")
	data2 := "Welcome to the NeverLand2!"
	file2, err := os.OpenFile(fileName2, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Fatal(err)
	}
	_, err = file2.WriteString(data2)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err = file2.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	// Open and read the file
	file3, err := os.Open(fileName2)
	if err != nil {
		log.Fatal(err)
	}
	content, err := io.ReadAll(file3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(content))

	defer func() {
		if err = file3.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	// Add code to Append
	data3 := " Appended Data"
	file4, err := os.OpenFile(fileName2, os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		log.Fatal(err)
	}
	_, err = file4.WriteString(data3)
	if err != nil {
		log.Fatal(err)
	}

	content, err = io.ReadAll(file4)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(content))

	defer func() {
		if err = file4.Close(); err != nil {
			fmt.Println(err)
		}
	}()
}
