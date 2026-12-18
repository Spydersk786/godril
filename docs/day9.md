# Add request ID Middleware
- Injected a request id into request Header
- Pass a handler to middleware and use http.HandlerFunc(func(w responseWriter, r *Response)) to return a handler and call handler.ServeHttp(w,r) inside it to pass the request to next handler