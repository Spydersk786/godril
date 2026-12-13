package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/Spydersk786/godril/api-gateway/internal/middleware"
)

type Backend struct{
	name string
	url  *url.URL
	proxy *httputil.ReverseProxy
}

type routeMap map[string][]*httputil.ReverseProxy

func main(){
	backendList := []*Backend{
		{name: "backend1", url: &url.URL{Scheme: "http", Host: "localhost:8081"},},
		{name: "backend2", url: &url.URL{Scheme: "http", Host: "localhost:8082"},},
		{name: "backend3", url: &url.URL{Scheme: "http", Host: "localhost:8083"},},
	}

	for _, backend := range(backendList){
		backend.proxy = httputil.NewSingleHostReverseProxy(
			backend.url,
		)
	}

	pathList := []string{"/user","/billing"}

	routeMap := make(routeMap)
	routeMap[pathList[0]]=[]*httputil.ReverseProxy{backendList[0].proxy,backendList[1].proxy}
	routeMap[pathList[1]]=[]*httputil.ReverseProxy{backendList[1].proxy,backendList[2].proxy}

	middlewareRegistry := middleware.NewMiddlewareRegistry()
	middlewareRegistry.RegisterMiddleware(pathList[0],middleware.RequestIDMiddleware)
	middlewareRegistry.RegisterMiddleware(pathList[1],middleware.RequestIDMiddleware)

	mux := http.NewServeMux()

	for path, proxy := range(routeMap){
		// skip if proxy len is 0
		handler := http.Handler(proxy[0]) // A single proxy would later be decided by LB 
		for _ , middleware := range(middlewareRegistry.MiddlewareMap[path]){
			handler = middleware(handler)
		}
		mux.Handle(path, handler)
	}

	srv := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	srv.ListenAndServe()
}