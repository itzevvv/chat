package data

import (
	"database/sql"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func CreateAndOpenAccountDb() *sql.DB {
	db, err := sql.Open("sqlite", "accounts.sqlite")
	if err != nil {
		panic(err)
	}

	defer db.Close()

	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS
accounts (
	did TEXT,
	passwordBcrypt TEXT
);`)

	if err != nil {
		panic(err)
	}
	db.Close()

	db, err = sql.Open("sqlite", "accounts.sqlite")
	if err != nil {
		panic(err)
	}

	return db
}

func CreateAccount(did string, username string, passwordPlain string) error {
	log.Println("Attempting to create account for", did)

	// TODO: verify did string is in the right format?

	passwordBcrypt, err := bcrypt.GenerateFromPassword([]byte(passwordPlain), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	db := CreateAndOpenAccountDb()
	defer db.Close()

	var amount int

	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM accounts WHERE did = ? LIMIT 1);", did).Scan(&amount); err != nil {
		log.Println("Error occurred while attempting to check for account presence:", err)
	}

	if amount < 1 {
		if _, err := db.Exec("INSERT INTO accounts (did, passwordBcrypt) VALUES(?, ?);", did, string(passwordBcrypt)); err != nil {
			log.Println("=== FAILED TO CREATE ACCOUNT WITH ERROR:", err)
		}
	} else {
		return errors.New("Account " + did + " already exists")
	}

	return nil
}

func CheckIfAccountExistsWithPassword(did string, passwordPlain string) error {
	db := CreateAndOpenAccountDb()
	defer db.Close()

	rows, err := db.Query("SELECT did, passwordBcrypt FROM accounts WHERE did = ? LIMIT 1;", did)

	if err != nil {
		log.Println("Error occurred while attempting to check for account presence:", err)
	}

	defer rows.Close()

	var (
		foundDid    string
		foundBcrypt string
	)

	for rows.Next() {
		err = rows.Scan(&foundDid, &foundBcrypt)
		if err != nil {
			log.Println("err while scanning:", err)
		}

		if err := bcrypt.CompareHashAndPassword([]byte(foundBcrypt), []byte(passwordPlain)); err != nil {
			log.Println("err:", err)
		}
	}

	return nil
}
