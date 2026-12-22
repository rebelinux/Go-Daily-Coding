package main

import (
	"database/sql"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var schema = `
CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		hashed_password TEXT NOT NULL,
		createdate DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
`

type USERS struct {
	Name     string
	email    string
	password string
}

func main() {
	dbName := "data.db"

	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		fmt.Println("closing database connection")
		if err = db.Close(); err != nil {
			fmt.Printf("error closing database connection: %v", err)
		}
	}()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sucefully connected to databse!")

	err = createTable(db)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Sucefullusersy initialize database")

	usersdb := []USERS{
		{Name: "Alice", email: "alice@example.com", password: "password1"},
		{Name: "Bob", email: "bob@example.com", password: "password2"},
		{Name: "Charlie", email: "charlie@example.com", password: "password3"},
		{Name: "Diana", email: "diana@example.com", password: "password4"},
		{Name: "Ethan", email: "ethan@example.com", password: "password5"},
	}

	for _, v := range usersdb {
		lastid, err := createUsers(db, v.Name, v.email, v.password)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("User %s id is %d\n", v.Name, lastid)
	}
}

func createTable(db *sql.DB) error {
	_, err := db.Exec(schema)
	if err != nil {
		return err
	}
	return nil
}

func createUsers(db *sql.DB, name, email, hashedPassword string) (int64, error) {
	stmt := `INSERT INTO users (name, email, hashed_password) VALUES (?,?,?)`

	hash, err := bcrypt.GenerateFromPassword([]byte(hashedPassword), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	result, err := db.Exec(stmt, name, email, string(hash))
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}
