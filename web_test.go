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
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1456"`) || !strings.Contains(body, `"porta":14560`) {
		t.Fatal(body)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Proxima Centauri") || !strings.Contains(body, `"outer_oort"`) {
		t.Fatal(body)
	}
}

func TestExploreEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader(`{"au":50000}`)))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"zone":"outer_oort"`) || !strings.Contains(body, `"au":50000`) {
		t.Fatal(body)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader(`{"au":-3}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("negative au should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/explore", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET explore should 405")
	}
}

func TestIndexServesPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Oort Cloud Explorer") {
		t.Fatal("index")
	}
}
