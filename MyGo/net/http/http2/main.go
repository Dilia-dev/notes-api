package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

var (
	nextID int
	mu     sync.Mutex
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func newID() int {
	mu.Lock()
	defer mu.Unlock()
	nextID++
	return nextID
}

func postUserHandle(w http.ResponseWriter, r *http.Request) {
	user := User{}
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		log.Printf("error parsing json %v", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	user.ID = newID()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("encoding err %v", err)
	}

}

func userHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	user := User{ID: id, Name: "Alice"}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("encoding err %v", err)
	}

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", userHandler)
	mux.HandleFunc("POST /users", postUserHandle)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

}
