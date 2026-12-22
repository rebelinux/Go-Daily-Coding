package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
)

// Todo
// Add sorting support

func calculateDirFileCount(parent, directory string) int {
	dir, err := os.ReadDir(fmt.Sprintf("%s/%s", parent, directory))
	if err == nil {
		o := len(dir)
		return o
	}
	return 0
}

func getDirectoryContent(name string) (string, []string) {
	dir, err := os.ReadDir(name)
	dirslice := []string{}
	if err == nil {
		for i := range dir {
			if dir[i].Type().IsDir() {
				dirslice = append(dirslice, dir[i].Name())
			}
		}
		return name, dirslice
	}
	return name, dirslice
}

func main() {
	var path = flag.String("path", "/", "The path to scan for files count")

	flag.Parse()

	// if path == nil {}

	root, dir := getDirectoryContent(*path)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 10, ' ', 0)
	defer w.Flush()
	fmt.Fprintln(w, "Directory Name\tNumber of Files")

	for i := range dir {
		fmt.Fprintf(w, "%s\t%d\n", dir[i], calculateDirFileCount(root, dir[i]))
	}
}
