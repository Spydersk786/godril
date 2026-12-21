package loadbalancer

import (
	"net/http"
	"sync"

	"github.com/Spydersk786/godril/api-gateway/internal/config"
)

type RoundRobinLB struct{
	backends []*config.Backend
	routeMap config.RouteMap
	countMap map[config.Path]int
	lock     *sync.RWMutex
}

func NewRoundRobinLB(backends []*config.Backend, routeMap config.RouteMap) (*RoundRobinLB){
	countMap := make(map[config.Path]int)
	for path := range routeMap{
		countMap[path]=0
	}

	return &RoundRobinLB{
		backends: backends,
		routeMap: routeMap,
		countMap: countMap,
		lock: &sync.RWMutex{},
	}
}

func (rrlb *RoundRobinLB) ServeHTTP(w http.ResponseWriter,r *http.Request){
	path := config.Path(r.URL.Path)
	rrlb.lock.Lock()
	len := len(rrlb.routeMap[path])
	cnt := rrlb.countMap[path]
	cnt++
	rrlb.countMap[path]=cnt
	proxy := rrlb.routeMap[path][cnt%len].Proxy
	rrlb.lock.Unlock()
	proxy.ServeHTTP(w,r)
}