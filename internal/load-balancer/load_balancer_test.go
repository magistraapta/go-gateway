package load_balancer

import "testing"

func TestRoundRobinCycles(t *testing.T) {
	servers := []string{"Server1", "Server2", "Server3"}
	rr := NewLoadBalancer(servers)

	for i := 0; i < 10; i++ {
		got := rr.Next()
		want := servers[(i+1)%len(servers)]
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
