package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func downloader(url, outputfile string) error {
	savefile, err := os.Create(outputfile)
	if err != nil {
		log.Panic(err)
	}

	defer savefile.Close()

	result, err := http.Get(url)
	if err != nil {
		log.Panic(err)
	}

	defer result.Body.Close()

	// Check that the server actually returned 200 OK
	if result.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", result.Status)
	}

	body, err := io.ReadAll(result.Body)
	if err != nil {
		log.Fatal(err)
	}

	_, err = savefile.Write(body)
	if err != nil {
		log.Fatal(err)
	}

	return nil

}

func main() {

	err := downloader("https://file-examples.com/storage/fee523c7176b00d709d1da1/2017/10/file_example_JPG_100kB.jpg", "./file_example_JPG_100kB.jpg")

	if err != nil {
		log.Panic(err)
	}

}
