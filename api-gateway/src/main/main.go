package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/Spydersk786/godril/api-gateway/internal/config"
	"github.com/Spydersk786/godril/api-gateway/internal/loadbalancer"
	"github.com/Spydersk786/godril/api-gateway/internal/middleware"
)

type Config struct{
	Listen_addr string `yaml:"listen_addr"`
	RouteMap 	map[string]Route `yaml:"routes"`
} 

type Route struct{
	Middlewares []string `yaml:"middlewares"`
	Backends	[]string `yaml:"backends"`
}

func main(){
	var yamlCfg = Config{}

	file, err := os.ReadFile("./api-gateway/config.yaml"); if err != nil {
		log.Fatalf("error reading file %v \n", err)
	}

	err = yaml.Unmarshal(file, &yamlCfg); if err != nil {
		log.Fatalf("Can't unmarshall the file content: %v \n", err)
	}

	var allBackends = make(map[string]*config.Backend)

	for _ , route := range(yamlCfg.RouteMap){
		for _, backend := range(route.Backends){
			_ , exists := allBackends[backend]; if exists {
				continue
			}

			targetUrl, err := url.Parse(backend); if err != nil {
				log.Printf("Can't parse the url %s \n", targetUrl)
				continue
			}

			allBackends[backend] = &config.Backend{
				Url: targetUrl,
				Proxy: httputil.NewSingleHostReverseProxy(targetUrl),
			}
		}
	}

	var middlewareRegistry = map[string]middleware.Middleware{
		"Request_ID" : middleware.RequestIDMiddleware,
	}

	var allRoutes = make(config.RouteMap)

	for path, route := range(yamlCfg.RouteMap){
		route_backends := make([]*config.Backend, 0) 
		
		for _, backend := range(route.Backends){
			route_backends = append(route_backends, allBackends[backend])
		}

		allRoutes[config.Path(path)] = config.Route{
			Middlewares : route.Middlewares,
			Backends: route_backends,
		}
	}

	mux := http.NewServeMux()

	for path, route := range(allRoutes){
		lb := loadbalancer.NewRoundRobinLB(route.Backends)
		handler := http.Handler(lb)

		for _, middleware := range(route.Middlewares){
			handler = middlewareRegistry[middleware](handler)
		}

		mux.Handle(string(path), handler)
	}

	srv := &http.Server{
		Addr: yamlCfg.Listen_addr,
		Handler: mux,
	}

	srv.ListenAndServe()
}