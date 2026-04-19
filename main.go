package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	var err error
	dbConn := os.Getenv("DATABASE_URL")
	db, err = sql.Open("postgres", dbConn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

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

	http.HandleFunc("/api/register", handleRegister)
	http.HandleFunc("/api/users-list", handleUsersList)
	http.HandleFunc("/api/form", handleForm)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Backend listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func enableCors(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func handleForm(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	fmt.Fprint(w, `
		<h2>Register New User</h2>
		<form hx-post="/api/register" hx-target="#content" hx-swap="innerHTML">
			<div class="form-group">
				<label>First Name</label>
				<input type="text" name="first_name" required>
			</div>
			<div class="form-group">
				<label>Last Name</label>
				<input type="text" name="last_name" required>
			</div>
			<div class="form-group">
				<label>Age</label>
				<input type="number" name="age" required>
			</div>
			<div class="form-group">
				<label>Address</label>
				<input type="text" name="address" required>
			</div>
			<button type="submit">Submit Registration</button>
		</form>
	`)
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	fmt.Fprint(w, `<div class="success">User registered successfully! <button hx-get="/api/users-list" hx-target="#content">View All Users</button></div>`)
}

func handleUsersList(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)
	rows, err := db.Query("SELECT first_name, last_name, age, address FROM users")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	html := `<h2>Registered Users</h2>
	<table>
		<thead>
			<tr>
				<th>First Name</th>
				<th>Last Name</th>
				<th>Age</th>
				<th>Address</th>
			</tr>
		</thead>
		<tbody>`

	count := 0
	for rows.Next() {
		var fn, ln, addr string
		var age int
		if err := rows.Scan(&fn, &ln, &age, &addr); err != nil {
			continue
		}
		html += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%d</td><td>%s</td></tr>", fn, ln, age, addr)
		count++
	}

	if count == 0 {
		html += "<tr><td colspan='4'>No users found.</td></tr>"
	}

	html += `</tbody></table>`
	fmt.Fprint(w, html)
}
