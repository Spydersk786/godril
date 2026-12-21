package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/Spydersk786/godril/api-gateway/internal/middleware"
	"github.com/Spydersk786/godril/api-gateway/internal/loadbalancer"
	"github.com/Spydersk786/godril/api-gateway/internal/config"
)

func main(){
	backendList := []*config.Backend{
		{Name: "backend1", Url: &url.URL{Scheme: "http", Host: "localhost:8081"},},
		{Name: "backend2", Url: &url.URL{Scheme: "http", Host: "localhost:8082"},},
		{Name: "backend3", Url: &url.URL{Scheme: "http", Host: "localhost:8083"},},
	}

	for _, backend := range(backendList){
		backend.Proxy = httputil.NewSingleHostReverseProxy(
			backend.Url,
		)
	}

	pathList := []config.Path{"/user","/billing"}

	routeMap := make(config.RouteMap)
	routeMap[pathList[0]]=[]*config.Backend{backendList[0],backendList[1]}
	routeMap[pathList[1]]=[]*config.Backend{backendList[1],backendList[2]}

	middlewareRegistry := middleware.NewMiddlewareRegistry()
	middlewareRegistry.RegisterMiddleware(pathList[0],middleware.RequestIDMiddleware)
	middlewareRegistry.RegisterMiddleware(pathList[1],middleware.RequestIDMiddleware)

	lb := loadbalancer.NewRoundRobinLB(backendList,routeMap)

	mux := http.NewServeMux()

	for _, path := range(pathList){
		// skip if proxy len is 0
		handler := http.Handler(lb)
		for _ , middleware := range(middlewareRegistry.MiddlewareMap[path]){
			handler = middleware(handler)
		}
		mux.Handle(string(path), handler)
	}

	srv := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	srv.ListenAndServe()
}