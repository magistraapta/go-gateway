package proxy

import (
	load_balancer "api-gateway/internal/load-balancer"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type Proxy struct {
	balancer load_balancer.LoadBalancer
	reverse  *httputil.ReverseProxy
}

func NewProxy(balancer load_balancer.LoadBalancer) *Proxy {
	p := &Proxy{balancer: balancer}
	p.reverse = &httputil.ReverseProxy{
		Rewrite: p.rewrite,
		Transport: &http.Transport{
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   100,
			ResponseHeaderTimeout: 5 * time.Second,
		},
	}

	return p
}

func (p *Proxy) rewrite(pr *httputil.ProxyRequest) {
	server := p.balancer.Next()
	target, err := url.Parse(server)
	if err != nil {
		log.Printf("failed to parse target URL: %v", err)
		return
	}

	pr.SetURL(target)
	pr.SetXForwarded()
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.reverse.ServeHTTP(w, r)
}
