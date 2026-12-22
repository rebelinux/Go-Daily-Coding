package main

import (
	"fmt"
	"os"
	"slices"
	"text/tabwriter"
)

// Todo
// Add pasing argument from the console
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
		slices.Sort(dirslice)
		return name, dirslice
	}
	return name, dirslice
}

func main() {
	root, dir := getDirectoryContent("/home/rebelinux")

	// m := make(map[string]int)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 10, ' ', 0)
	defer w.Flush()
	fmt.Fprintln(w, "Directory Name\tNumber of Files")

	for i := range dir {
		fmt.Fprintf(w, "%s\t%d\n", dir[i], calculateDirFileCount(root, dir[i]))
		// m[dir[i]] = calculateDirFileCount(root, dir[i])
	}
}
