package classify

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandlerMissingName(t *testing.T) {
	gender := "male"
	h := NewHandler(NewService(fakeClient{response: genderizeResponse{Name: "john", Gender: &gender, Probability: 0.99, Count: 1234}}))

	req := httptest.NewRequest(http.MethodGet, "/api/classify", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.Code)
	}
	if got := res.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("expected cors *, got %s", got)
	}

	var body errorResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if body.Status != "error" || body.Message != "Missing or empty name parameter" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestHandlerNameNotString(t *testing.T) {
	gender := "male"
	h := NewHandler(NewService(fakeClient{response: genderizeResponse{Name: "john", Gender: &gender, Probability: 0.99, Count: 1234}}))

	req := httptest.NewRequest(http.MethodGet, "/api/classify?name=john&name=doe", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", res.Code)
	}

	var body errorResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if body.Status != "error" || body.Message != "name is not a string" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestHandlerSuccess(t *testing.T) {
	gender := "male"
	h := NewHandler(NewService(fakeClient{response: genderizeResponse{Name: "john", Gender: &gender, Probability: 0.99, Count: 1234}}))

	req := httptest.NewRequest(http.MethodGet, "/api/classify?name=john", nil)
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}

	var body successResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if body.Status != "success" {
		t.Fatalf("expected success, got %s", body.Status)
	}
	if body.Data.SampleSize != 1234 {
		t.Fatalf("expected sample_size 1234, got %d", body.Data.SampleSize)
	}
	if !body.Data.IsConfident {
		t.Fatal("expected is_confident true")
	}
	if _, err := time.Parse(time.RFC3339, body.Data.ProcessedAt); err != nil {
		t.Fatalf("invalid processed_at: %v", err)
	}
}
