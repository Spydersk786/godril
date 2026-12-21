package config

import (
	"net/http/httputil"
	"net/url"
)

type Backend struct{
	Url  *url.URL
	Proxy *httputil.ReverseProxy
}

type Path string

type RouteMap map[Path]Route

type Route struct{
	Backends []*Backend
	Middlewares []string
}