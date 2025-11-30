package main

import (
	"fmt"
	"net/http"
)

type User struct {
	FistName  string 
	LastName   string
	Email      string
	Age 	  int
}

// create an in memeory database
var UserData = make(map[int]User)

func init() {
	fmt.Println("Database process starting...")
}

func main() {
	// Using mux for handling routes
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)

	// Create a user
	mux.HandleFunc("POST /users/create", routes.CreateUser)

	// Listen and server
	fmt.Println("Starting server on :9090")
	http.ListenAndServe(":9090", mux)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the Home Page!")
}

