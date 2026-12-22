package main

import (
	"fmt"
	"slices"
)

type TodoList struct {
	Index int    `json:"Index"`
	Todo  string `json:"Todo"`
}

func main() {
	var index int

	todos := []TodoList{}

	index = len(todos)
	todos = append(todos, TodoList{Index: index, Todo: "Learn Go"})

	index = len(todos)
	todos = append(todos, TodoList{Index: index, Todo: "Practice Go"})

	index = len(todos)
	todos = append(todos, TodoList{Index: index, Todo: "Learn Go"})

	index = len(todos)
	todos = append(todos, TodoList{Index: index, Todo: "Delete Go"})

	index = len(todos)
	todos = append(todos, TodoList{Index: index, Todo: "Add Go"})

	todos = slices.Delete(todos, 2, 3)

	fmt.Println(todos)

	newtodos := []TodoList{}

	for i, data := range todos {
		newtodo := TodoList{Index: i, Todo: data.Todo}
		newtodos = append(newtodos, newtodo)
	}

	fmt.Println(newtodos)

}
