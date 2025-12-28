package main

import (
	"database/sql"
	"net/http"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {

	connSTR := "postgres://postgres:bobby478@localhost:5432/postgres?sslmode=disable"
	db, err := sql.Open("postgres", connSTR)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal(err)
		return
	}		
	log.Println("db connected successfully")

	

	// start HTTP server
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello MAN what's up")
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}

createTable(db) 


func createTable(db *sql.DB) {
	query := `CREATE TABLE IF NOT EXISTS product (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	price NUMERIC(6,2) NOT NULL,
	available BOOLEAN,
	created timestamp DEFAULT NOW()
)`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
		return
	}
	log.Println("Table created successfully")
}