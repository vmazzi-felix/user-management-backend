package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	Address   string `json:"address"`
}

var db *sql.DB

func main() {
	var err error
	dbConn := os.Getenv("DATABASE_URL")
	db, err = sql.Open("postgres", dbConn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Simple migration
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		first_name TEXT,
		last_name TEXT,
		age INT,
		address TEXT
	)`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/api/users", handleUsersAPI)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	// Enable CORS for frontend
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method == "POST" {
		firstName := r.FormValue("first_name")
		lastName := r.FormValue("last_name")
		age := r.FormValue("age")
		address := r.FormValue("address")

		_, err := db.Exec("INSERT INTO users (first_name, last_name, age, address) VALUES ($1, $2, $3, $4)",
			firstName, lastName, age, address)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Return a success message or the updated list fragment for HTMX
		fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>", firstName, lastName, age, address)
		return
	}

	if r.Method == "GET" {
		rows, err := db.Query("SELECT first_name, last_name, age, address FROM users")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var fn, ln, addr string
			var age int
			if err := rows.Scan(&fn, &ln, &age, &addr); err != nil {
				continue
			}
			fmt.Fprintf(w, "<tr><td>%s</td><td>%s</td><td>%d</td><td>%s</td></tr>", fn, ln, age, addr)
		}
	}
}

func handleUsersAPI(w http.ResponseWriter, r *http.Request) {
    // Basic JSON API if needed, but HTMX uses the /users endpoint returning HTML
}
