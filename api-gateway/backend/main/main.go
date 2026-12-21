package main

import (
	"fmt"
	"log"
	"net/http"
)

func main(){
	startBackends(3)
	ch := make(chan int)
	<- ch
}

func startBackends(count int){
	for i:=1;i<=count;i++ {
		mux := http.NewServeMux()

		if(i<=2){
			mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
				log.Printf("RequestID: %s", r.Header.Get("X-Request-ID"))
				w.Write([]byte("List of users: (user1,user2)"))
				// w.WriteHeader(http.StatusBadRequest)
				log.Printf("Reached backend %d", i)
			})
		}

		if(i>=2){
			mux.HandleFunc("GET /billing", func(w http.ResponseWriter, r *http.Request) {
				log.Printf("RequestID: %s", r.Header.Get("X-Request-ID"))
				w.Write([]byte("Bill is being generated please try again later"))
				// w.WriteHeader(http.StatusBadRequest)
				log.Printf("Reached backend %d", i)
			})
		}
		
		addr := fmt.Sprintf(":808%d",i)

		srv := &http.Server{
			Addr: addr,
			Handler: mux,
		}

		go srv.ListenAndServe()
	}
}