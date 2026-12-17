package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Method: %s, Path: %s\n", r.Method, r.URL.Path)
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(time.Now().Format(time.RFC3339)))
}
func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/", helloHandler)
	mux.HandleFunc("/time", timeHandler)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

}
