package middleware

import (
	"net/http"
)

type middleware func(http.Handler) http.Handler

type middlewareRegistry struct{
	MiddlewareMap map[string][]middleware
}

func NewMiddlewareRegistry() *middlewareRegistry{
	return &middlewareRegistry{
		MiddlewareMap: make(map[string][]middleware),
	}
}

func (mr *middlewareRegistry) RegisterMiddleware(path string,mw middleware){
	_ , exists := mr.MiddlewareMap[path]
	if !exists{
		mr.MiddlewareMap[path] = make([]middleware, 0)
	}

	mr.MiddlewareMap[path] = append(mr.MiddlewareMap[path], mw)
}

func RequestIDMiddleware(handler http.Handler) http.Handler{
	return handler
}



