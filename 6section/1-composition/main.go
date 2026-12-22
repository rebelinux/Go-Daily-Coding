package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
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
	Address
}

type Address struct {
	Street  string
	City    string
	State   string
	ZipCode int
}

type EmployeeDbRow struct {
	ID int
	Employee
}

func (e Employee) GetEmployeePostalAddress() string {
	return fmt.Sprintf("Street: %s, City: %s State: %s, Zip Code: %d", e.Address.Street, e.Address.City, e.Address.State, e.Address.ZipCode)
}

var db *sql.DB

func newEmployee(FirstName, LastName, Position string, Salary float64, IsActive bool, address Address) (int64, error) {
	if findIfEmployeeExistByName(FirstName, LastName) {
		return 0, fmt.Errorf("User already exist. Quitting!")
	}
	newemployee := Employee{
		FirstName: FirstName,
		LastName:  LastName,
		Position:  Position,
		Salary:    Salary,
		IsActive:  IsActive,
		JoinedAt:  time.Now(),
		Address:   address,
	}

	empid, err := newemployee.addEmployee()

	if err != nil {
		return empid, err
	}

	return empid, nil
}

func findIfEmployeeExistById(id int) bool {
	employees := make([]EmployeeDbRow, 0)

	result, err := db.QueryContext(
		context.Background(),
		`SELECT * FROM employee WHERE id=?;`, id,
	)

	if err != nil {
		log.Fatal(err)
		return true
	}

	for result.Next() {
		var employee EmployeeDbRow
		if err := result.Scan(
			&employee.ID, &employee.FirstName, &employee.LastName, &employee.Position, &employee.Salary, &employee.IsActive, &employee.JoinedAt,
		); err != nil {
			fmt.Println("Error in employee query: %w\n", err)
		}
		employees = append(employees, employee)
	}

	if err := result.Err(); err != nil {
		log.Fatal(err)
	}

	defer result.Close()

	if len(employees) > 0 {
		return true
	}

	return false
}

func findIfEmployeeExistByName(FirstName, LastName string) bool {
	employees := make([]EmployeeDbRow, 0)

	result, err := db.QueryContext(
		context.Background(),
		`SELECT * FROM employee WHERE firstname=? AND lastname=?;`, FirstName, LastName,
	)

	if err != nil {
		log.Fatal(err)
		return true
	}

	for result.Next() {
		var employee EmployeeDbRow
		if err := result.Scan(
			&employee.ID, &employee.FirstName, &employee.LastName, &employee.Position, &employee.Salary, &employee.IsActive, &employee.JoinedAt,
		); err != nil {
			fmt.Println("Error in employee query: %w\n", err)
		}
		employees = append(employees, employee)
	}

	if err := result.Err(); err != nil {
		log.Fatal(err)
	}

	defer result.Close()

	if len(employees) > 0 {
		return true
	}

	return false
}

func deleteEmployeeByID(id int) (bool, error) {

	result, err := db.ExecContext(
		context.Background(),
		`DELETE FROM employee WHERE id=?;;`, id,
	)
	rowseffected, err := result.RowsAffected()

	if err != nil || rowseffected == 0 {
		return false, fmt.Errorf("Unable to delete employee: %w", err)
	}

	return true, nil
}

func displayAllEmployee() {
	employees := make([]EmployeeDbRow, 0)
	result, err := db.QueryContext(
		context.Background(),
		`SELECT * FROM employee;`,
	)
	if err != nil {
		fmt.Println("Error in employee query: %w\n", err)
	}

	defer result.Close()

	for result.Next() {
		var employee EmployeeDbRow
		if err := result.Scan(
			&employee.ID, &employee.FirstName, &employee.LastName, &employee.Position, &employee.Salary, &employee.IsActive, &employee.JoinedAt,
		); err != nil {
			fmt.Println("Error in employee query: %w\n", err)
		}
		employees = append(employees, employee)
	}

	if err := result.Err(); err != nil {
		log.Fatal(err)
	}

	for _, user := range employees {
		fmt.Printf("ID: %d, Name: %s %s, Position: %s, Active: %t, Onboarding Date: %s\n", user.ID, user.FirstName, user.LastName, user.Position, user.IsActive, user.JoinedAt.Format("02-01-2006"))
	}
	fmt.Println()
}

func findEmployeeByName(FirstName, LastName string) *[]Employee {
	employeesrows := make([]EmployeeDbRow, 0)
	result, err := db.QueryContext(
		context.Background(),
		`SELECT * FROM employee WHERE firstname=? AND lastname=?;`, FirstName, LastName,
	)
	if err != nil {
		fmt.Println("Error in employee query: %w\n", err)
		return nil
	}

	defer result.Close()

	for result.Next() {
		var employeerow EmployeeDbRow
		if err := result.Scan(
			&employeerow.ID, &employeerow.FirstName, &employeerow.LastName, &employeerow.Position, &employeerow.Salary, &employeerow.IsActive, &employeerow.JoinedAt,
		); err != nil {
			fmt.Println("Error in employee query: %w\n", err)
		}
		employeesrows = append(employeesrows, employeerow)
	}

	if err := result.Err(); err != nil {
		log.Fatal(err)
	}

	employees := make([]Employee, 0)

	for _, user := range employeesrows {
		e := Employee{
			ID:        user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Position:  user.Position,
			Salary:    user.Salary,
			IsActive:  user.IsActive,
			JoinedAt:  user.JoinedAt,
		}
		employees = append(employees, e)
	}
	return &employees
}

func findAllEmployeeByPosition(position string) *[]Employee {
	employeesrows := make([]EmployeeDbRow, 0)
	pattern := "%" + position + "%"
	result, err := db.QueryContext(
		context.Background(),
		`SELECT * FROM employee WHERE position LIKE ?;`, pattern,
	)
	if err != nil {
		fmt.Println("Error in employee query: %w\n", err)
		return nil
	}

	defer result.Close()

	for result.Next() {
		var employeerow EmployeeDbRow
		if err := result.Scan(
			&employeerow.ID, &employeerow.FirstName, &employeerow.LastName, &employeerow.Position, &employeerow.Salary, &employeerow.IsActive, &employeerow.JoinedAt,
		); err != nil {
			fmt.Println("Error in employee query: %w\n", err)
		}
		employeesrows = append(employeesrows, employeerow)
	}

	if err := result.Err(); err != nil {
		log.Fatal(err)
	}

	employees := make([]Employee, 0)

	for _, user := range employeesrows {
		e := Employee{
			ID:        user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Position:  user.Position,
			Salary:    user.Salary,
			IsActive:  user.IsActive,
			JoinedAt:  user.JoinedAt,
		}
		employees = append(employees, e)
	}
	return &employees
}

func initEmployeeDB(path string) error {

	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=ON", path)

	var err error
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
		return err
	}
	// Enforce a single-writer bottleneck to avoid database lock errors under load
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	// 2. Create a table using db.Exec
	createTableSQL := `CREATE TABLE IF NOT EXISTS employee (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		firstname TEXT NOT NULL,
		lastname TEXT NOT NULL,
		position TEXT NOT NULL,
		salary TEXT NOT NULL,
		isactive BOOLEAN NOT NULL,
		joinedat DATETIME DEFAULT CURRENT_TIMESTAMP
		);`
	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatalf("Failed to create table: %v", err)
		return err
	}
	return nil
}

func (e Employee) addEmployee() (int64, error) {
	result, err := db.ExecContext(
		context.Background(),
		`INSERT INTO employee (firstname, lastname, position, salary, isactive, joinedat) VALUES (?,?,?,?,?,?);`, e.FirstName, e.LastName, e.Position, e.Salary, e.IsActive, e.JoinedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert employee: %w", err)
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}
	return id, nil
}

func main() {

	path := "./employee.db"

	err := initEmployeeDB(path)

	defer db.Close()

	if err != nil {
		log.Fatal("error initializing DB connection: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("error initializing DB connection: ping error: ", err)
	}

	// newEmployee("Jon", "Colon", "SeniorProgrammer", 123333, true)

	var firstname string
	var lastname string
	var position string
	var salary float64
	var isactive bool
	var address string
	var street string
	var city string
	var state string
	var zipcode int

	// fmt.Println(findAllEmployeeByPosition("Programmer"))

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

			fmt.Print("Want to Enter Address: Y/N ")
			fmt.Scan(&address)

			switch address {
			case "Y":
				fmt.Print("Street: ")
				fmt.Scan(&street)
				fmt.Print("City: ")
				fmt.Scan(&city)
				fmt.Print("State: ")
				fmt.Scan(&state)
				fmt.Print("Zip Code: ")
				fmt.Scan(&zipcode)
				fmt.Println()
			}

			addressstr := Address{
				Street:  street,
				City:    city,
				State:   state,
				ZipCode: zipcode,
			}
			if address == "Y" {
				userid, err := newEmployee(firstname, lastname, position, salary, isactive, addressstr)
				if err == nil {
					fmt.Printf("User with id: %d successfully created.\n", userid)
				} else {
					fmt.Printf("Unable to add employee: %s\n", err)
				}
			} else {
				userid, err := newEmployee(firstname, lastname, position, salary, isactive, addressstr)
				if err == nil {
					fmt.Printf("User with id: %d successfully created.\n", userid)
				} else {
					fmt.Printf("Unable to add employee: %s\n", err)
				}
			}
		case "L":
			fmt.Println("------- Listing all Employee in DB -------")
			displayAllEmployee()
		case "D":
			fmt.Print("First Name: ")
			fmt.Scan(&firstname)
			fmt.Print("Last Name: ")
			fmt.Scan(&lastname)
			userid := findEmployeeByName(firstname, lastname)
			for _, u := range *userid {
				deleteEmployeeByID(u.ID)
			}
		case "S":
			fmt.Print("First Name: ")
			fmt.Scan(&firstname)
			fmt.Print("Last Name: ")
			fmt.Scan(&lastname)
			a := findEmployeeByName(firstname, lastname)
			fmt.Println()

			if a != nil {
				fmt.Printf("-------- Display Employee Information by Name (%s %s) --------\n", firstname, lastname)
				for _, employee := range *a {
					fmt.Println()
					fmt.Printf("ID: %d\n", employee.ID)
					fmt.Printf("FirstName: %s\n", employee.FirstName)
					fmt.Printf("LastName: %s\n", employee.LastName)
					fmt.Printf("Position: %s\n", employee.Position)
				}
				break
			}
			fmt.Printf("User %s %s not found.\n", firstname, lastname)
		case "P":
			fmt.Print("Position: ")
			fmt.Scan(&position)
			userbyposition := findAllEmployeeByPosition(position)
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
