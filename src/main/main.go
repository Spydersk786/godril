package main

import (
	"log"

	"github.com/Spydersk786/godril/internal/server"
	"github.com/Spydersk786/godril/internal/storage"
)

func main(){
	store, err := storage.NewStorage("./dir"); if err != nil {
		log.Fatal(err)
	}

	svr := server.NewServer(":8080", store)
	
	err = svr.Start(); if err != nil {
		log.Fatal(err)
	}
}