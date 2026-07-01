package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRootHandlerStatusOK(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	RootHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	if rec.Body.String() != "Hello World!" {
		t.Errorf("Expected body 'Hello World!', got '%s'", rec.Body.String())
	}
}

func TestRootHandlerMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest("POST", "/", nil)
	rec := httptest.NewRecorder()

	RootHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}
