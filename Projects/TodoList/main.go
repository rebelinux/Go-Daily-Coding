package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"os"
	"slices"
)

type TodoList struct {
	Index int    `json:"Index"`
	Todo  string `json:"Todo"`
}

func addContenttoTodoList(t []TodoList, task string) ([]byte, error) {
	newt := TodoList{
		Index: len(t) + 1,
		Todo:  task,
	}
	t = append(t, newt)
	newtodos := sortTodoList(t)
	if newtodos != nil {
		return json.Marshal(newtodos, jsontext.Multiline(true), jsontext.WithIndent("\t"))
	}

	return json.Marshal(t, jsontext.Multiline(true), jsontext.WithIndent("\t"))
}

func sortTodoList(t []TodoList) *[]TodoList {
	var newtodo TodoList
	var newtodos []TodoList

	for i, data := range t {
		newtodo = TodoList{Index: i, Todo: data.Todo}
		newtodos = append(newtodos, newtodo)
	}
	return &newtodos
}

func delContentInTodoList(t []TodoList, index int) ([]byte, error) {
	t = slices.Delete(t, index, index+1)
	newtodos := sortTodoList(t)
	if newtodos == nil {
		return json.Marshal(newtodos, jsontext.Multiline(true), jsontext.WithIndent("\t"))
	}

	return json.Marshal(newtodos, jsontext.Multiline(true), jsontext.WithIndent("\t"))
}

func listContentTodoList(t []TodoList) {
	if len(t) == 0 {
		fmt.Println("Error: Empty ToDo list, Quiting!")
		os.Exit(0)
	}

	fmt.Println("------ Printing ToDo List Content ------")
	for _, data := range t {
		fmt.Printf("Task %d: %s\n", data.Index, data.Todo)
	}
}

func showTodoHelp() {
	fmt.Println("Todo List help")
	fmt.Println("Usage: todo [option]")
	fmt.Println("Options:")
	fmt.Println("  -add \"<task>\"    Add a task")
	fmt.Println("  -delete <number> Delete a task by its displayed number")
	fmt.Println("  -list            List all tasks")
	fmt.Println("  -gui             Launch the graphical todo list")
	fmt.Println("  -help            Show this help message")
}

func main() {

	const path = "./todo.json"

	var add = flag.String("add", "", "The taks to add")
	var delete = flag.Int("delete", 0, "The task number to delete")
	var list = flag.Bool("list", false, "List the todo database")
	var help = flag.Bool("help", false, "Display Help")
	var gui = flag.Bool("gui", false, "Launch the graphical todo list")

	flag.Parse()

	file, err := os.ReadFile(path)

	if err != nil {
		if os.IsNotExist(err) {
			file = []byte("[]")
		} else {
			panic(err)
		}
	}

	var todos []TodoList

	if err := json.Unmarshal(file, &todos); err != nil {
		panic(err)
	}

	if *gui {
		if err := runTodoGUI(path, todos); err != nil {
			panic(err)
		}
		return
	}

	switch {
	case *add != "":
		updateData, err := addContenttoTodoList(todos, *add)
		err = os.WriteFile(path, updateData, 0644)
		if err != nil {
			panic(err)
		}
	case *delete != 0:
		updateData, err := delContentInTodoList(todos, *delete-1)
		err = os.WriteFile(path, updateData, 0644)
		if err != nil {
			panic(err)
		}
	case *list:
		listContentTodoList(todos)
	case *help:
		showTodoHelp()
	default:
		showTodoHelp()
	}
}
