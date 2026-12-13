
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = make(map[int]User)
var nextID = 1

func userHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {

	case http.MethodPost:
		var user User
		if json.NewDecoder(r.Body).Decode(&user) != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}

		user.ID = nextID
		nextID++
		users[user.ID] = user

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(user)

	case http.MethodGet:
		idText := strings.TrimPrefix(r.URL.Path, "/users/")

		if idText == "" {
			json.NewEncoder(w).Encode(users)
			return
		}

		id, err := strconv.Atoi(idText)
		if err != nil {
			http.Error(w, "Invalid user ID", 400)
			return
		}

		user, exists := users[id]
		if !exists {
			http.Error(w, "User not found", 404)
			return
		}

		json.NewEncoder(w).Encode(user)

	case http.MethodPut:
		idText := strings.TrimPrefix(r.URL.Path, "/users/")
		id, err := strconv.Atoi(idText)

		if err != nil {
			http.Error(w, "Invalid user ID", 400)
			return
		}

		if _, exists := users[id]; !exists {
			http.Error(w, "User not found", 404)
			return
		}

		var user User
		if json.NewDecoder(r.Body).Decode(&user) != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}

		user.ID = id
		users[id] = user
		json.NewEncoder(w).Encode(user)

	case http.MethodDelete:
		idText := strings.TrimPrefix(r.URL.Path, "/users/")
		id, err := strconv.Atoi(idText)

		if err != nil {
			http.Error(w, "Invalid user ID", 400)
			return
		}

		if _, exists := users[id]; !exists {
			http.Error(w, "User not found", 404)
			return
		}

		delete(users, id)
		fmt.Fprintln(w, `{"message":"User deleted successfully"}`)

	default:
		http.Error(w, "Method not allowed", 405)
	}
}

func main() {
	http.HandleFunc("/users", userHandler)
	http.HandleFunc("/users/", userHandler)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
