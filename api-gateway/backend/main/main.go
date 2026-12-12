package main

import (
	"log"
	"net/http"
)

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte{1,2,3,4})
		// w.WriteHeader(http.StatusBadRequest)
		log.Print("Reached a backend")
	})

	srv := &http.Server{
		Addr: ":8081",
		Handler: mux,
	}

	srv.ListenAndServe()
}