package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

type Contact struct {
	Id    int
	Name  string
	Email string
	Phone string
}

var ErrDivisionByZero = errors.New("division by zero")
var ErrNumTooLarge = errors.New("number too large")

var contactlist []Contact
var contactIndexName map[string]int
var nextid int = 1

func init() {
	contactlist = make([]Contact, 0)
	contactIndexName = make(map[string]int)
}

func addContactUser(name, email, phone string) bool {
	if _, exist := contactIndexName[name]; exist {
		fmt.Println("User already exist. Quitting!")
		return false
	}
	newcontact := Contact{
		Id:    nextid,
		Name:  name,
		Email: email,
		Phone: phone,
	}
	contactlist = append(contactlist, newcontact)
	contactIndexName[name] = len(contactlist) - 1
	fmt.Printf("Added userid %d to contact\n", nextid)
	nextid++
	return true
}

func findContactByName(name string) *Contact {
	index, exists := contactIndexName[name]
	if exists {
		return &contactlist[index]
	}
	return nil
}

func deleteContactByName(name string) bool {
	index, exists := contactIndexName[name]
	if exists {
		contactlist = slices.Delete(contactlist, index, index+1)
		return true
	}
	return false
}

func listAllContacts() {

	fmt.Println("--- Listing Contacts ---")
	if len(contactlist) == 0 {
		fmt.Println("No contact list found")
	}
	for i, user := range contactlist {

		fmt.Printf("%d. ID: %d, Name: %s, Email: %s, Phone: %s\n", i+1, user.Id, user.Name, user.Email, user.Phone)
	}
	fmt.Println("")
}

func main() {
	for {
		fmt.Println("Select a option: ")
		fmt.Println(" A - Add a user: ")
		fmt.Println(" D - Delete a user: ")
		fmt.Println(" S - Search for user: ")
		fmt.Println(" L - List all user: ")
		fmt.Println(" Q - Quit: ")

		var option string

		fmt.Scan(&option)

		switch option {
		case "A":
			var name string
			var email string
			var phone string
			fmt.Print("Name: ")
			fmt.Scan(&name)
			fmt.Print("Email: ")
			fmt.Scan(&email)
			fmt.Print("Phone: ")
			fmt.Scan(&phone)

			if !addContactUser(name, email, phone) {
				fmt.Printf("Unable to add user: %s\n", name)
				break
			}
			fmt.Print(contactlist)
		case "L":
			listAllContacts()
		case "D":
			var name string
			fmt.Print("Name: ")
			fmt.Scan(&name)
			deleteContactByName(name)
		case "S":
			var name string
			fmt.Print("Name: ")
			fmt.Scan(&name)
			a := findContactByName(name)

			if a != nil {
				fmt.Println("Display user Information")
				fmt.Printf("Id: %d\n", a.Id)
				fmt.Printf("Name: %s\n", a.Name)
				fmt.Printf("Email: %s\n", a.Email)
				fmt.Printf("Phone: %s\n", a.Phone)
				break
			}
			fmt.Printf("User %s not found.\n", name)
		case "Q":
			os.Exit(0)
		default:
			fmt.Println("Restart loop")
		}
	}

}
