package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write([]byte("hello\n"))
}

func main() {

	http.HandleFunc("/hello", hello)

	fmt.Println("Backend running on port 8080")

	http.ListenAndServe(":8080", nil)
}