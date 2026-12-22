package main

import (
	"fmt"
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var schema = `
CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		hashed_password BLOB NOT NULL,
		createdat DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`

func main() {
	dbName := "data.db"
	_ = os.Remove(dbName)
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		fmt.Println("closing database connection")
		if err = db.Close(); err != nil {
			fmt.Printf("error closing database connection: %v",err)
		}
	}()
	
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Sucefully connected to databse!")
	
	_, err = db.Exec(schema)
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("Sucefully initialize database")
	
}
