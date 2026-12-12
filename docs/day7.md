# API Gateway
## Requirement
- Accept connection from client and forwards it to backend (Acts as a reverse proxy) based on url.
- Load balance the request among the backends that have the requested service using token bucket algo.
- Rate limit requests to each url based on src ip.
- Add logging and failure handling
- Handle concurrent connections
- Add authentication at gateway so we dont have to authenticate at service level
- Add observability and monitoring using prometheus and grafana

## Components
- Backend
- Gateway
- Client
- LB
- Logger
- Proxy
- Panic Recovery
- Authentication
- Observability

## Things to watch
- X-Forwarded-For to get the actual client ip if it may be behind a proxy
- Add a request ID to each request for logging purpose

## Notes
- Use mux as router
- httputil.NewSingleHostReverseProxy for proxing the request to backend
- Implement http.ResponseWriter to make a dummy writer to pass to proxy to have control
