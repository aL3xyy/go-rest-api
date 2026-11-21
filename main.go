package main

import (
	"fmt"
	"net/http"
	"study/handlers"
)

func main() {
	fmt.Println("REST API STARTING...")

	http.HandleFunc("/hello", handlers.HelloHandler)

	http.ListenAndServe(":8080", nil)
}
