package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenAPIDocument(t *testing.T) {
	engine := New(nil)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /swagger/doc.json status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var document struct {
		Swagger string `json:"swagger"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode Swagger document: %v", err)
	}
	if document.Swagger != "2.0" {
		t.Fatalf("Swagger version = %q, want %q", document.Swagger, "2.0")
	}
}

func TestGeneratedRoutes(t *testing.T) {
	engine := New(nil)

	for _, path := range []string{"/", "/health"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		engine.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusOK)
		}
	}
}

func TestSwaggerUI(t *testing.T) {
	engine := New(nil)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /swagger/index.html status = %d, want %d", recorder.Code, http.StatusOK)
	}
}
