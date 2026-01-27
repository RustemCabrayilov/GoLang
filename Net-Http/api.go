package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type api struct {
	addr string
}

var users = []User{User{ID: 1, Name: "Alice"}, User{ID: 2, Name: "Bob"}}

func (*api) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(users)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (*api) createUsersHandler(w http.ResponseWriter, r *http.Request) {
	var payload User
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u := User{
		ID:   len(users) + 1,
		Name: payload.Name,
	}
	if err = insertUser(u); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
func insertUser(u User) error {
	if u.Name == "" {
		return errors.New("Name is required")
	}
	for _, user := range users {
		if user.Name == u.Name {
			return errors.New("User already exists")
		}
	}
	users = append(users, u)
	return nil
}
