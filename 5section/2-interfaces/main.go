package main

import "fmt"

type Person interface {
	getName() string
}

type Employee struct {
	ID   int
	Name string
}

type HREmloyee struct {
	ID   int
	Name string
}

func (e Employee) getName() string {
	return e.Name
}

func (e HREmloyee) getName() string {
	return e.Name
}

func displayname(p Person) {
	fmt.Println(p.getName())
}

func main() {

	jon := Employee{
		ID:   1,
		Name: "Jon",
	}

	jane := HREmloyee{
		ID:   2,
		Name: "Jane",
	}

	displayname(jon)
	displayname(jane)

}
