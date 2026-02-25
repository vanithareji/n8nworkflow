package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

// Serve static files

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("mysql", "root:mysqlpwd@tcp(localhost:3306)/cem")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.Handle("/", http.FileServer(http.Dir("./static")))

	mux.HandleFunc("/api/login", LoginHandler)
	mux.HandleFunc("/api/tasks", AuthMiddleware(TaskHandler))
	mux.HandleFunc("/api/register", AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		role := r.Context().Value("role").(string)
		if role != "admin" {
			http.Error(w, "Forbidden: Admins only", http.StatusForbidden)
			return
		}
		RegisterHandler(w, r)
	}))

	log.Println("Server online at http://localhost:8081")
	http.ListenAndServe(":8081", mux)
}
