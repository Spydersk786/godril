package middleware

import (
	"net/http"

	"github.com/Spydersk786/godril/api-gateway/internal/config"
)

type middleware func(http.Handler) http.Handler

type middlewareRegistry struct{
	MiddlewareMap map[config.Path][]middleware
}

func NewMiddlewareRegistry() *middlewareRegistry{
	return &middlewareRegistry{
		MiddlewareMap: make(map[config.Path][]middleware),
	}
}

func (mr *middlewareRegistry) RegisterMiddleware(path config.Path,mw middleware){
	_ , exists := mr.MiddlewareMap[path]
	if !exists{
		mr.MiddlewareMap[path] = make([]middleware, 0)
	}

	mr.MiddlewareMap[path] = append(mr.MiddlewareMap[path], mw)
}



