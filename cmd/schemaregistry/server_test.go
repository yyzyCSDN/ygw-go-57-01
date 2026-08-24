package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	app := NewApp(Config{Addr: "127.0.0.1:0", WebDir: "web"})
	mux := newMux(app)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("unexpected payload: %v", payload)
	}
}

func TestRegisterEndpoint(t *testing.T) {
	app := NewApp(Config{Addr: "127.0.0.1:0", WebDir: "web"})
	mux := newMux(app)
	body := `{"name":"order","number":1,"fields":[{"name":"id","type":"string","required":true}]}`
	request := httptest.NewRequest(http.MethodPost, "/api/schemas", bytes.NewBufferString(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
