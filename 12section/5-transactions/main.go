package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log"
	"time"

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
CREATE TABLE IF NOT EXISTS profile (
		user_id INTEGER PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
		avatar TEXT NOT NULL,
		createdate DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
`

type USERS struct {
	Name     string
	email    string
	password string
	avatar   string
}

type user struct {
	Id         int       `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Password   string    `json:"_"`
	Createdate time.Time `json:"createat"`
	Profile    Profile   `json:"profile"`
}

type Profile struct {
	UserID     int       `json:"user_id"`
	Avatar     string    `json:"avatar"`
	Createdate time.Time `json:"createat"`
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

	// usersdb := []USERS{
	// 	{Name: "Alice", email: "alice@example.com", password: "password1", avatar: "avatar1"},
	// 	{Name: "Bob", email: "bob@example.com", password: "password2", avatar: "avatar2"},
	// 	{Name: "Charlie", email: "charlie@example.com", password: "password3", avatar: "avatar3"},
	// 	{Name: "Diana", email: "diana@example.com", password: "password4", avatar: "avatar4"},
	// 	{Name: "Ethan", email: "ethan@example.com", password: "password5", avatar: "avatar5"},
	// }

	// for _, v := range usersdb {
	// 	lastid, err := createUsers(db, v.Name, v.email, v.password, v.avatar)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	fmt.Printf("User %s id is %d\n", v.Name, lastid)
	// }

	userbyemail, err := getUserByEmail(db, "bob@example.com")
	if err != nil {
		log.Fatal(err)
	}
	bs, err := json.MarshalIndent(userbyemail, "", " ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Displaying User by email")
	fmt.Println(string(bs))

	// fmt.Printf("User with email %s found: Name: %s, Email: %s, CreatedAt: %s\n", userbyemail.Email, userbyemail.Name, userbyemail.Email, userbyemail.Createdate)

	usersbyname, err := getUserByName(db, "Alice%")

	fmt.Println("Displaying User by name")

	for _, u := range usersbyname {
		// fmt.Printf("User with name %s found: Name: %s, Email: %s, CreatedAt: %s\n", u.Name, u.Name, u.Email, u.Createdate)
		bs, err := json.MarshalIndent(u, "", " ")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(bs))
	}
}

func createTable(db *sql.DB) error {
	_, err := db.Exec(schema)
	if err != nil {
		return err
	}
	return nil
}

func createUsers(db *sql.DB, name, email, hashedPassword, avatar string) (int64, error) {
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	
	defer func(){
		if err = tx.Rollback(); err != nil {
			fmt.Printf("error rolling transaction connection: %v", err)
		}
	}()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO users (name, email, hashed_password) VALUES (?,?,?)`)
	if err != nil {
		return 0, err
	}

	defer func() {
		if err = stmt.Close(); err != nil {
			fmt.Printf("error closing Prepare connection: %v", err)
		}
	}()

	hash, err := bcrypt.GenerateFromPassword([]byte(hashedPassword), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	result, err := stmt.ExecContext(ctx, name, email, string(hash))
	if err != nil {
		return 0, err
	}

	userid, err := result.LastInsertId()

	profileStm, err := tx.PrepareContext(ctx, "INSERT INTO profile (user_id, avatar) VALUES(?, ?)")
	if err != nil {
		return 0, err
	}

	_, err = profileStm.ExecContext(ctx, userid, avatar)
	if err != nil {
		return 0, err
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return userid, nil
}

func getUserByName(db *sql.DB, name string) ([]user, error) {
	stmt, err := db.Prepare("SELECT u.id, u.name, u.email, u.createdate, u.hashed_password, p.user_id, p.avatar, p.createdate FROM users u INNER JOIN profile p ON p.user_id = u.id WHERE u.name LIKE ?")
	if err != nil {
		return nil, err
	}

	defer func() {
		if err = stmt.Close(); err != nil {
			fmt.Printf("error closing Prepare connection: %v", err)
		}
	}()

	var usertmp user
	users := make([]user, 0)

	rows, err := stmt.Query(name)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err = rows.Close(); err != nil {
			fmt.Printf("error closing query connection: %v", err)
		}
	}()

	for rows.Next() {
		err = rows.Scan(&usertmp.Id, &usertmp.Name, &usertmp.Email, &usertmp.Createdate, &usertmp.Password, &usertmp.Profile.UserID, &usertmp.Profile.Avatar, &usertmp.Profile.Createdate)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}
		users = append(users, usertmp)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func getUserByEmail(db *sql.DB, email string) (*user, error) {
	stmt, err := db.Prepare("SELECT u.id, u.name, u.email, u.createdate, u.hashed_password, p.user_id, p.avatar, p.createdate FROM users u INNER JOIN profile p ON p.user_id = u.id WHERE u.email = ?")
	if err != nil {
		return nil, err
	}

	defer func() {
		if err = stmt.Close(); err != nil {
			fmt.Printf("error closing Prepare connection: %v", err)
		}
	}()

	var usertmp user

	rows := stmt.QueryRow(email)

	err = rows.Scan(&usertmp.Id, &usertmp.Name, &usertmp.Email, &usertmp.Createdate, &usertmp.Password, &usertmp.Profile.UserID, &usertmp.Profile.Avatar, &usertmp.Profile.Createdate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &usertmp, nil
}
