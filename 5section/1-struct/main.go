package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Employee struct {
	ID        int
	FirstName string
	LastName  string
	Position  string
	Salary    float64
	IsActive  bool
	JoinedAt  time.Time
}

var newid = 1

func newEmployee(FirstName, LastName, Position string, Salary float64, IsActive bool, employee *[]Employee) bool {
	if findIfEmployeeExistByName(FirstName, LastName, *employee) {
		fmt.Println("User already exist. Quitting!")
		return false
	}
	ID := newid
	newid++
	newemployee := Employee{
		ID:        ID,
		FirstName: FirstName,
		LastName:  LastName,
		Position:  Position,
		Salary:    Salary,
		IsActive:  IsActive,
		JoinedAt:  time.Now(),
	}

	*employee = append(*employee, newemployee)

	if findIfEmployeeExistById(ID, *employee) {
		return true
	}

	return false
}

func findIfEmployeeExistById(id int, employee []Employee) bool {
	hasEven := slices.ContainsFunc(employee, func(u Employee) bool {
		return u.ID == id
	})
	return hasEven
}

func findIfEmployeeExistByName(FirstName, LastName string, employee []Employee) bool {
	hasEven := slices.ContainsFunc(employee, func(u Employee) bool {
		return u.FirstName == FirstName && u.LastName == LastName
	})
	return hasEven
}

func deleteEmployeeByID(id int, employee *[]Employee) (bool, error) {
	for i, n := range *employee {
		if n.ID == id {
			*employee = slices.Delete(*employee, i, i+1)
			return true, nil
		}
	}
	return false, fmt.Errorf("Employee with ID %d not found\n", id)
}

func displayAllEmployee(employee []Employee) {
	for _, user := range employee {
		fmt.Printf("ID: %d, Name: %s %s, Position: %s, Active: %t, Onboarding Date: %s\n", user.ID, user.FirstName, user.LastName, user.Position, user.IsActive, user.JoinedAt.Format("02-01-2006"))
	}
	fmt.Println()
}

func findEmployeeByName(FirstName, LastName string, employee []Employee) *Employee {
	for _, u := range employee {
		if u.FirstName == FirstName && u.LastName == LastName {
			return &u
		}
	}
	return nil
}

func findAllEmployeeByPosition(position string, employee []Employee) *[]Employee {
	emp := make([]Employee, 0)
	for _, u := range employee {
		if strings.Contains(u.Position, position) {
			emp = append(emp, u)
		}
	}
	return &emp
}

func main() {

	var firstname string
	var lastname string
	var position string
	var salary float64
	var isactive bool

	var orgEmployeesDB = make([]Employee, 0)

	newEmployee("JOn", "Colon", "SeniorProgrammer", 1221121, true, &orgEmployeesDB)
	newEmployee("Jane", "Cruz", "JuniorProgrammer", 1221121, true, &orgEmployeesDB)
	newEmployee("Jesus", "Christ", "DirectorIT", 1221121, true, &orgEmployeesDB)

	// fmt.Println(findAllEmployeeByPosition("Programmer", orgEmployeesDB))

	for {
		fmt.Println()
		fmt.Println("Select a option: ")
		fmt.Println(" A - Add a user: ")
		fmt.Println(" D - Delete a user: ")
		fmt.Println(" S - Search for user: ")
		fmt.Println(" L - List all user: ")
		fmt.Println(" P - List all user by Position: ")
		fmt.Println(" Q - Quit: ")
		fmt.Println()
		fmt.Print(">: ")

		var option string

		fmt.Scan(&option)

		switch option {
		case "A":
			fmt.Print("First Name: ")
			fmt.Scan(&firstname)
			fmt.Print("Last Name: ")
			fmt.Scan(&lastname)
			fmt.Print("Position: ")
			fmt.Scan(&position)
			fmt.Print("Salary: ")
			fmt.Scan(&salary)
			fmt.Print("Is Active: ")
			fmt.Scan(&isactive)
			fmt.Println()

			if !newEmployee(firstname, lastname, position, salary, isactive, &orgEmployeesDB) {
				fmt.Printf("Unable to add user: %s %s\n", firstname, lastname)
				// break
			} else {
				fmt.Printf("Added user: %s %s to DB\n", firstname, lastname)
			}
		case "L":
			fmt.Println("------- Listing all Employee in DB -------")
			displayAllEmployee(orgEmployeesDB)
		case "D":
			fmt.Print("First Name: ")
			fmt.Scan(&firstname)
			fmt.Print("Last Name: ")
			fmt.Scan(&lastname)
			userid := findEmployeeByName(firstname, lastname, orgEmployeesDB)
			deleteEmployeeByID(userid.ID, &orgEmployeesDB)
		case "S":
			fmt.Print("First Name: ")
			fmt.Scan(&firstname)
			fmt.Print("Last Name: ")
			fmt.Scan(&lastname)
			a := findEmployeeByName(firstname, lastname, orgEmployeesDB)
			fmt.Println()

			if a != nil {
				fmt.Println("Display user Information")
				fmt.Printf("ID: %d\n", a.ID)
				fmt.Printf("FirstName: %s\n", a.FirstName)
				fmt.Printf("LastName: %s\n", a.LastName)
				fmt.Printf("Position: %s\n", a.Position)
				break
			}
			fmt.Printf("User %s %s not found.\n", firstname, lastname)
		case "P":
			fmt.Print("Position: ")
			fmt.Scan(&position)
			userbyposition := findAllEmployeeByPosition(position, orgEmployeesDB)
			fmt.Println()

			if userbyposition != nil {
				fmt.Printf("-------- Display Employee Information by position (%s) --------\n", position)
				for _, employee := range *userbyposition {
					fmt.Println()
					fmt.Printf("ID: %d\n", employee.ID)
					fmt.Printf("FirstName: %s\n", employee.FirstName)
					fmt.Printf("LastName: %s\n", employee.LastName)
					fmt.Printf("Position: %s\n", employee.Position)
				}
			} else {
				fmt.Printf("Users in position %s not found.\n", position)
			}

		case "Q":
			os.Exit(0)
		default:
			fmt.Println("Restart loop")
		}
	}
}
