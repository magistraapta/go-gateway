package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeBalancer struct {
	addr string
}

func (f *fakeBalancer) Next() string { return f.addr }

func TestProxyForwardsRequestAndResponse(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "ok") // must come before WriteHeader
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from backend"))
	}))

	defer backend.Close()

	p := NewProxy(&fakeBalancer{addr: backend.URL})
	frontend := httptest.NewServer(p)
	defer frontend.Close()

	resp, err := http.Get(frontend.URL + "/test")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Backend") != "ok" {
		t.Fatal("backend response header not forwarded")
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "hello from backend" {
		t.Fatalf("expected 'hello from backend', got %q", string(body))
	}
}

func TestReturn502IfBackendDown(t *testing.T) {
	p := NewProxy(&fakeBalancer{addr: "http://127.0.0.1:1"})
	frontend := httptest.NewServer(p)
	defer frontend.Close()

	resp, err := http.Get(frontend.URL + "/test")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 502 {
		t.Fatalf("expected 502, got %d", resp.StatusCode)
	}
}

//
//func TestForwardRequestBody(t *testing.T) {
//	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//		w.Header().Set("X-Backend", "ok")
//		w.WriteHeader(http.StatusOK)
//		w.Write([]byte("hello from backend"))
//	}))
//}
