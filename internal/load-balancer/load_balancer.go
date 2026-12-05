package load_balancer

import "sync/atomic"

type LoadBalancer interface {
	Next() string
}

type RoundRobin struct {
	servers []string
	counter int64
}

func NewLoadBalancer(servers []string) *RoundRobin {
	return &RoundRobin{
		servers: servers,
	}
}

func (r *RoundRobin) Next() string {
	idx := atomic.AddInt64(&r.counter, 1)
	return r.servers[int(idx)%len(r.servers)]
}
