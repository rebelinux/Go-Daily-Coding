package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func downloader(url, destdir string) error {
	filename := filepath.Base(url)
	filePath := filepath.Join(destdir, filename)

	savefile, err := os.Create(filePath)
	if err != nil {
		return err
	}

	defer savefile.Close()

	result, err := http.Get(url)
	if err != nil {
		_ = os.Remove(filePath)
		return err
	}

	defer result.Body.Close()

	// Check that the server actually returned 200 OK
	if result.StatusCode != http.StatusOK {
		_ = os.Remove(filePath)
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

func SequentialDownloader(url []string, destDir string) error {
	if _, err := os.ReadDir(destDir); err == nil {
		fmt.Printf("Directory %s already exist\n", destDir)
	} else {
		fmt.Printf("Creating directory %s\n", destDir)
		if err := os.Mkdir(destDir, 0755); err != nil {
			return err
		}
	}

	start := time.Now()
	for _, url := range url {
		if err := downloader(url, destDir); err != nil {
			fmt.Println("Error downloading", url, err)
			continue
		}
	}

	fmt.Printf("Download %s took %s\n", url, time.Since(start))
	return nil
}

func main() {

	files := []string{
		"https://filesamples.com/samples/document/pdf/sample2.pdf",
		"https://file-examples.com/storage/fe970058f16b0a1189e79f1/2017/10/file_example_JPG_100kB.jpg",
	}

	err := SequentialDownloader(files, "/home/rebelinux/files")

	if err != nil {
		log.Panic(err)
	}

}
