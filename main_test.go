package main

import (
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/health", nil)
	healthHandler(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
	if got := recorder.Body.String(); got != `{"service":"websocket-chat","status":"ok"}` {
		t.Fatalf("unexpected health response: %s", got)
	}
}

func TestAllowedOrigin(t *testing.T) {
	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{"same origin", "example.com", "https://example.com", true},
		{"untrusted origin", "example.com", "https://evil.example", false},
		{"missing origin", "example.com", "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "http://"+test.host+"/ws", nil)
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			if got := allowedOrigin(request); got != test.want {
				t.Fatalf("allowedOrigin() = %v, want %v", got, test.want)
			}
		})
	}
}
