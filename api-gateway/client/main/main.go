package main

import (
	"net/http"
)

func main(){
	count := 100
	SendParallelHttpRequest(count)
	switch { }
}

func SendParallelHttpRequest(count int){
	client := &http.Client{}

	for i:=0;i<count;i++{
		go client.Get("http://localhost:8080/user")

		go client.Get("http://localhost:8080/billing")
	}
}