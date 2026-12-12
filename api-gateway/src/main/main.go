package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ProxyResponseWriter struct{
	rw http.ResponseWriter
	statusCode int
}

func NewProxyResponseWriter(w http.ResponseWriter) *ProxyResponseWriter{
	return &ProxyResponseWriter{
		rw: w,
		statusCode: 0,
	}
}

func (prw *ProxyResponseWriter) Header() http.Header{
	return prw.rw.Header()
}

func (prw *ProxyResponseWriter) Write(response []byte) (int, error){
	if prw.statusCode == 0 { 
		prw.WriteHeader(http.StatusOK) 
	}
	return prw.rw.Write(response)
}

func (prw *ProxyResponseWriter) WriteHeader(status int){
	if prw.statusCode == 0 {
		prw.rw.WriteHeader(status)
		prw.statusCode=status
	}
}

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		targetUrl, _ := url.Parse("http://localhost:8081/")
		proxy := httputil.NewSingleHostReverseProxy(targetUrl)

		proxy.ServeHTTP(NewProxyResponseWriter(
			w,
		), r)
	})

	srv := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	srv.ListenAndServe()
}