package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Println("listening on :8500")

	err := http.ListenAndServe(":8500", nil)
	log.Fatal(err)
}
