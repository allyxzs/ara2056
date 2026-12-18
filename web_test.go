package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara2056"`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":6`) {
		t.Fatalf("demo api %d", rec.Code)
	}
}

func TestPostAPI(t *testing.T) {
	body := `{"items":[{"name":"x","human_skill_share":1,"automation_exposure":2,"retraining_access":3}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
	_ = http.MethodPost
}
