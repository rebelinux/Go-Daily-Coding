package main

import "fmt"

func main() {
	array := [2]int{}

	array[0] = 3
	array[1] = 22
	fmt.Printf("%T\n", array)
	fmt.Printf("%+v\n", array)

	for i := range len(array) {
		fmt.Printf("%d\n", array[i])
	}
}
