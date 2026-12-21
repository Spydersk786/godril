package config

import (
	"net/http/httputil"
	"net/url"
)

type Backend struct{
	Name string
	Url  *url.URL
	Proxy *httputil.ReverseProxy
}

type Path string

type RouteMap map[Path][]*Backend