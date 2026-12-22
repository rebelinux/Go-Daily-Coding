package main

import "fmt"

func main() {

	day := "Lunes"

	switch day {
	case "Lunes", "Martes":
		fmt.Println("Weekday alot of meetings")
	case "Miercoles", "Jueves":
		fmt.Println("Middle week alot of work")
	default:
		fmt.Println("End of week!")
	}

}
