package db

import (
	"database/sql"
	"fmt"
	"log"
)

func SetupDatabase() *sql.DB {
	dataSrcName := "postgres://postgres:password@localhost/project_fish_pond?sslmode=disable"
	db, err := sql.Open("postgres", dataSrcName)
	if err != nil {
		log.Fatal(err)
	}

	//check connection
	err = db.Ping()
	if err != nil {
		log.Fatal("cannot connect to database!")
	}
	fmt.Println("connect database successful!")

	return db
}
