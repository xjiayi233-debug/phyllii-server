package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	log.Println("http-bff scaffold listening on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
