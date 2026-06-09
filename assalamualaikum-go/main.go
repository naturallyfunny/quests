package main

import (
	"net/http"
)

func main() {
	http.HandleFunc("/", assalamualaikum)
	http.ListenAndServe(":8080", nil)
}
