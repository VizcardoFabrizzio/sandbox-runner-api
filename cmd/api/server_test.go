package main

import (
	"net/http"
	"testing"
	"time"
)

func TestNewServer(t *testing.T) {
	handler := http.NewServeMux()
	srv := newServer(":8080", handler)

	if srv.Addr != ":8080" {
		t.Fatalf("expected addr %q, got %q", ":8080", srv.Addr)
	}
	if srv.Handler != handler {
		t.Fatal("expected handler to be set")
	}
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("expected read header timeout %s, got %s", 5*time.Second, srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 15*time.Second {
		t.Fatalf("expected read timeout %s, got %s", 15*time.Second, srv.ReadTimeout)
	}
	if srv.WriteTimeout != 30*time.Second {
		t.Fatalf("expected write timeout %s, got %s", 30*time.Second, srv.WriteTimeout)
	}
	if srv.IdleTimeout != 60*time.Second {
		t.Fatalf("expected idle timeout %s, got %s", 60*time.Second, srv.IdleTimeout)
	}
	if srv.MaxHeaderBytes != 64*1024 {
		t.Fatalf("expected max header bytes %d, got %d", 64*1024, srv.MaxHeaderBytes)
	}
}
