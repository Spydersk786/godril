package loadbalancer

import (
	"net/http"
	"sync/atomic"

	"github.com/Spydersk786/godril/api-gateway/internal/config"
)

type RoundRobinLB struct{
	backends []*config.Backend
	count 	 uint64	
}
	
func NewRoundRobinLB(backends []*config.Backend) (*RoundRobinLB){
	return &RoundRobinLB{
		backends: backends,
	}
}

func (rrlb *RoundRobinLB) ServeHTTP(w http.ResponseWriter,r *http.Request){
	count := atomic.AddUint64(&rrlb.count, 1)
	var proxy http.Handler
	
	for i := range(rrlb.backends){
		proxy = rrlb.backends[(int(count)+i)%len(rrlb.backends)].Proxy
		break
	}

	proxy.ServeHTTP(w,r)
}