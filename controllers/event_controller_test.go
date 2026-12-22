package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"eventease/models"

	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ctrl := NewEventController(nil)
	r.GET("/health", ctrl.HealthCheck)
	r.POST("/api/events", ctrl.CreateEvent)
	r.GET("/api/events/:id", ctrl.GetEventByID)
	r.PUT("/api/events/:id", ctrl.UpdateEvent)
	r.DELETE("/api/events/:id", ctrl.DeleteEvent)
	return r
}

func TestParseEventID(t *testing.T) {
	id, err := parseEventID("42")
	if err != nil || id != 42 {
		t.Fatalf("parseEventID(42) = (%d, %v), want (42, nil)", id, err)
	}

	bad := []string{"", "0", "-1", "abc", "1.5"}
	for _, raw := range bad {
		if _, err := parseEventID(raw); err == nil {
			t.Errorf("expected error for id %q, got nil", raw)
		}
	}
}

func TestCreateEvent_InvalidJSONAndValidation(t *testing.T) {
	r := setupTestRouter()

	tests := []struct {
		name     string
		body     string
		wantCode int
	}{
		{"empty body", "", http.StatusBadRequest},
		{"malformed json", "{title:", http.StatusBadRequest},
		{"wrong type for capacity", `{"title":"A","location":"Hyd","event_date":"2027-01-15T10:00:00Z","category":"Tech","capacity":"two hundred"}`, http.StatusBadRequest},
		{"negative price", `{"title":"A","location":"Hyd","event_date":"2027-01-15T10:00:00Z","category":"Tech","capacity":50,"price":-10}`, http.StatusBadRequest},
		{"zero capacity", `{"title":"A","location":"Hyd","event_date":"2027-01-15T10:00:00Z","category":"Tech","capacity":0,"price":100}`, http.StatusBadRequest},
		{"invalid date", `{"title":"A","location":"Hyd","event_date":"not-a-date","category":"Tech","capacity":50,"price":100}`, http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/events", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.wantCode, rec.Body.String())
			}

			var resp models.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse error response JSON: %v", err)
			}
			if resp.Success {
				t.Errorf("expected success=false, got true")
			}
			if resp.Message == "" {
				t.Errorf("expected non-empty error message")
			}
		})
	}
}

func TestInvalidEventIDEndpoints(t *testing.T) {
	r := setupTestRouter()

	requests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/events/abc"},
		{http.MethodGet, "/api/events/0"},
		{http.MethodPut, "/api/events/-5"},
		{http.MethodDelete, "/api/events/invalid"},
	}

	for _, tc := range requests {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(`{}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s status = %d, want 400; body = %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestHealthCheck_NilDB(t *testing.T) {
	r := setupTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
}

