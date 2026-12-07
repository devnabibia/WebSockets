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

func TestHealthHandlerRejectsOtherMethods(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/health", nil)
	healthHandler(recorder, request)
	if recorder.Code != 405 {
		t.Fatalf("expected status 405, got %d", recorder.Code)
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

func TestCleanName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"  Dennis   Nangendo  ", "Dennis Nangendo"},
		{"", "Guest"},
		{"   ", "Guest"},
		{"A name longer than twenty four characters", "A name longer than twent"},
	}
	for _, test := range tests {
		if got := cleanName(test.input); got != test.want {
			t.Errorf("cleanName(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
