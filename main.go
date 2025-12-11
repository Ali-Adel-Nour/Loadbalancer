package main 


import (
    "fmt"
    "log"
    "net/http"
    "net/http/httputil"
    "net/url"
 
)

type Server interface{
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, req *http.Request)
}

type simpleServer struct{
	addr string
	proxy *httputil.ReverseProxy
}

func newSimpleServer(addr string) *simpleServer {
    serverUrl, err := url.Parse(addr)
    if err != nil {
        log.Fatal(err)
    }
    return &simpleServer{
        addr:  addr,
        proxy: httputil.NewSingleHostReverseProxy(serverUrl),
    }
}

type LoadBalancer struct{
	port string
	roundRobinCount int
	servers  []Server
}

func NewLoadBalancer(port string, servers []Server) *LoadBalancer {
	return &LoadBalancer{
		port: port,
		roundRobinCount: 0,
		servers: servers,
	}
}

func (s *simpleServer) Address() string {
	return s.addr
}

func (s *simpleServer) IsAlive() bool {
    // Simple check: try to connect or send a request
    resp, err := http.Get(s.addr + "/health")  
    if err != nil || resp.StatusCode != 200 {
        return false
    }
    return true
}

func (s *simpleServer) Serve(rw http.ResponseWriter, req *http.Request) {
	s.proxy.ServeHTTP(rw, req)
}

func (lb *LoadBalancer) getNextAvailableServer() Server {
	serverCount := len(lb.servers)
	for i := 0; i < serverCount; i++ {
		server := lb.servers[lb.roundRobinCount % serverCount]
		lb.roundRobinCount++
		if server.IsAlive() {
			return server
		}
	}
	return nil
}


func (lb *LoadBalancer) ServeProxy(rw http.ResponseWriter, req *http.Request) {
	targetServer := lb.getNextAvailableServer()
	if targetServer != nil {
		fmt.Printf("Forwarding request to %s\n", targetServer.Address())
		targetServer.Serve(rw, req)
	} else {
		http.Error(rw, "Service not available", http.StatusServiceUnavailable)
	}
}


func main (){
	servers := []Server{
		newSimpleServer("https://duckduckgo.com"),
		newSimpleServer("https://facebook.com"),
		newSimpleServer("https://google.com"),
	}
	lb := NewLoadBalancer("8080", servers)
	http.HandleFunc("/", lb.ServeProxy)
    fmt.Printf("Load Balancer started at :%s\n", lb.port)
	log.Fatal(http.ListenAndServe(":"+lb.port, nil))
}