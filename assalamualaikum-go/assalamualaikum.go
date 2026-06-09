package main

import(
	"fmt"
	"strings"
	"net/http"
)


func assalamualaikum(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "World"
	}
	fmt.Fprintf(w, "Assalamualaikum, %s!", name)
}
