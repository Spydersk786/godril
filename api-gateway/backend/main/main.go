package main

import (
	"log"
	"net/http"
)

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("RequestID: %s", r.Header.Get("X-Request-ID"))
		w.Write([]byte("List of users: (user1,user2)"))
		// w.WriteHeader(http.StatusBadRequest)
		log.Print("Reached a backend")
	})
	
	mux.HandleFunc("GET /billing", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("RequestID: %s", r.Header.Get("X-Request-ID"))
		w.Write([]byte("Bill is being generated please try again later"))
		// w.WriteHeader(http.StatusBadRequest)
		log.Print("Reached a backend")
	})

	srv1 := &http.Server{
		Addr: ":8081",
		Handler: mux,
	}

	srv2 := &http.Server{
		Addr: ":8082",
		Handler: mux,
	}

	go srv1.ListenAndServe()
	srv2.ListenAndServe()
}