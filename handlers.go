package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var c struct{ Username, Password string }
	json.NewDecoder(r.Body).Decode(&c)
	var u User
	err := db.QueryRow("SELECT id, role, password FROM users WHERE username = ?", c.Username).Scan(&u.ID, &u.Role, &u.Password)
	if err != nil || !CheckPasswordHash(c.Password, u.Password) {
		http.Error(w, "Unauthorized", 401)
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": u.ID, "role": u.Role, "exp": time.Now().Add(time.Hour * 24).Unix(),
	})
	tStr, _ := token.SignedString(jwtKey)
	json.NewEncoder(w).Encode(map[string]string{"token": tStr, "role": u.Role})
}

/*
	func RegisterHandler(w http.ResponseWriter, r *http.Request) {
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		if len(u.Username) < 3 {
			http.Error(w, "Username too short", 400)
			return
		}
		hash, _ := HashPassword("welcome123") // Default password
		db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", u.Username, hash, u.Role)
		w.WriteHeader(201)
	}
*/
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 2. Decode the new user data
	var newUser struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 3. Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), 10)
	if err != nil {
		http.Error(w, "Server error", 500)
		return
	}

	// 4. Insert into database
	_, err = db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
		newUser.Username, string(hashedPassword), newUser.Role)

	if err != nil {
		http.Error(w, "User already exists or DB error", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User created successfully"})
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	uid := r.Context().Value("user_id").(int)
	role := r.Context().Value("role").(string)

	switch r.Method {

	case "GET":
		q := r.URL.Query().Get("q")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if page < 1 {
			page = 1
		}
		if limit < 1 {
			limit = 10
		}

		sqlStr := "SELECT id, employee_id, title, status FROM tasks WHERE title LIKE ?"
		args := []interface{}{"%" + q + "%"}
		if role != "admin" {
			sqlStr += " AND employee_id = ?"
			args = append(args, uid)
		}
		sqlStr += " LIMIT ? OFFSET ?"
		args = append(args, limit, (page-1)*limit)

		rows, _ := db.Query(sqlStr, args...)
		tasks, _ := scanTasks(rows)
		json.NewEncoder(w).Encode(tasks)

	case "POST":
		var t Task
		json.NewDecoder(r.Body).Decode(&t)
		if strings.TrimSpace(t.Title) == "" {
			http.Error(w, "Title required", 400)
			return
		}
		db.Exec("INSERT INTO tasks (employee_id, title, status) VALUES (?, ?, 'pending')", uid, t.Title)
		w.WriteHeader(201)
	}

}
